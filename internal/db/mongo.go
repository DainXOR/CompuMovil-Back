package db

import (
	"context"
	"errors"
	"time"

	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/datatypes"
	"github.com/DainXOR/go-utils/reflex"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type mongoType struct {
	client *mongo.Client
	db     *mongo.Database
}

var _ InterfaceDBAccessor = (*mongoType)(nil)

func NewMongoAccessor() *mongoType {
	return &mongoType{}
}

func (m *mongoType) Connect(dbName, connectionString string) error {
	clientOpts := options.Client().ApplyURI(connectionString)
	client, err := mongo.Connect(clientOpts)
	if err != nil {
		logger.Error("Failed to connect to DB:", err)
		return err
	}

	ctx, cancel := m.Context()
	defer cancel()
	if err = client.Ping(ctx, readpref.Primary()); err != nil {
		logger.Error("Failed to ping DB:", err)
		return err
	}

	m.client = client
	m.db = client.Database(dbName)
	return nil
}
func (m *mongoType) Disconnect() error {
	if m.client != nil {
		err := m.client.Disconnect(context.Background())
		if err != nil {
			return err
		}
		m.client = nil
		m.db = nil
	}
	return nil
}
func (m mongoType) Migrate(models ...ModelInterface) error {
	return nil // No migrations needed for MongoDB
}
func (m mongoType) Context() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

func (m mongoType) CreateFilter(filter ...datatypes.SPair[string]) any {
	return bson.D{}
}

func (m mongoType) in(name string) *mongo.Collection {
	return m.db.Collection(name)
}
func (m mongoType) from(v ModelInterface) *mongo.Collection {
	// Use reflection to get the collection name from the struct
	collectionName := v.TableName()
	return m.in(collectionName)
}

func (m mongoType) InsertOne(element ModelInterface) datatypes.Result[OID] {
	ctx, cancel := m.Context()
	defer cancel()

	res, err := m.from(element).InsertOne(ctx, element)
	if err != nil {
		logger.Warning("Failed to insert document:", err)
		return datatypes.ResultErr[OID](err)
	}

	id, _ := ID.ToDB(res.InsertedID)
	return datatypes.ResultOk(id)
}
func (m mongoType) InsertMany(elements ...ModelInterface) datatypes.Result[[]OID] {
	if len(elements) == 0 {
		return datatypes.ResultErr[[]OID](Err.InvalidInput())
	}

	ctx, cancel := m.Context()
	defer cancel()

	var results []OID
	for i, element := range elements {
		res, err := m.from(element).InsertOne(ctx, element)
		if err != nil {
			logger.Warning("Failed to insert document:", err)
			logger.Info("Inserted documents before failure:", i)

			return datatypes.ResultOf(results, err, true)
		}
		id, _ := ID.ToDB(res.InsertedID)
		results = append(results, id)
	}
	return datatypes.ResultOk(results)
}

func (m mongoType) FindOne(filter any, model ModelInterface) datatypes.Result[ModelInterface] {
	ctx, cancel := m.Context()
	defer cancel()

	concreteModel := reflex.InstanceOfUnderlying(model)
	err := m.from(model).FindOne(ctx, filter).Decode(concreteModel)
	if errors.Is(err, mongo.ErrNoDocuments) {
		logger.Debug("No document found for filter:", filter)
		return datatypes.ResultErr[ModelInterface](Err.NotFound())
	}

	model = reflex.AsDeref(concreteModel).(ModelInterface)
	return datatypes.ResultOf(model, err, err != nil)
}
func (m mongoType) FindMany(filter any, model ModelInterface) datatypes.Result[[]ModelInterface] {
	ctx, cancel := m.Context()
	defer cancel()

	cursor, err := m.from(model).Find(ctx, filter)
	if err != nil {
		logger.Error("Failed to find documents:", err)
		return datatypes.ResultErr[[]ModelInterface](err)
	}
	defer cursor.Close(ctx)

	concreteSlice := reflex.SliceOfUnderlying(model)
	cursorErr := cursor.All(ctx, &concreteSlice)
	temp := reflex.AsSliceOfNoPtr[ModelInterface](concreteSlice)

	return datatypes.ResultOf(temp, cursorErr, cursorErr != nil)
}

func (m mongoType) UpdateOne(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	update := bson.D{{Key: "$set", Value: model}}
	updateResult, err := m.from(model).UpdateOne(ctx, filter, update)
	if err != nil {
		logger.Error("Failed to update document:", err)
		return err
	}
	if updateResult.MatchedCount == 0 {
		logger.Warning("No documents matched the filter for update:", filter)
		return Err.NotFound()
	}
	if updateResult.ModifiedCount == 0 {
		logger.Warning("No documents were modified by the update:", update)
		return Err.NotModified()
	}

	return nil
}
func (m mongoType) UpdateMany(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	update := bson.D{{Key: "$set", Value: model}}
	res, err := m.from(model).UpdateMany(ctx, filter, update)
	if err != nil {
		logger.Warning("Failed to update documents:", err)
		return err
	}
	if res.MatchedCount == 0 {
		logger.Warning("No documents matched the filter for update:", filter)
		return Err.NotFound()
	}
	if res.ModifiedCount == 0 {
		logger.Warning("No documents were modified by the update:", update)
		return Err.NotModified()
	}

	return nil
}

func (m mongoType) PatchOne(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	update := bson.D{{Key: "$set", Value: model}}
	updateResult, err := m.from(model).UpdateOne(ctx, filter, update)
	if err != nil {
		logger.Error("Failed to patch document:", err)
		return err
	}
	if updateResult.MatchedCount == 0 {
		logger.Warning("No documents matched the filter for update:", filter)
		return Err.NotFound()
	}
	if updateResult.ModifiedCount == 0 {
		logger.Warning("No documents were modified by the update:", update)
		return Err.NotModified()
	}

	return nil
}
func (m mongoType) PatchMany(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	update := bson.D{{Key: "$set", Value: model}}
	updateResult, err := m.from(model).UpdateMany(ctx, filter, update)
	if err != nil {
		logger.Error("Failed to update documents:", err)
		return err
	}
	if updateResult.MatchedCount == 0 {
		logger.Warning("No documents matched the filter for update:", filter)
		return Err.NotFound()
	}
	if updateResult.ModifiedCount == 0 {
		logger.Warning("No documents were modified by the update:", update)
		return Err.NotModified()
	}

	return nil
}

func (m mongoType) SoftDeleteOne(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	update := bson.M{"$set": bson.M{"deleted_at": time.Now()}}
	updateResult, err := m.from(model).UpdateOne(ctx, filter, update)
	if err != nil {
		logger.Error("Failed to soft delete document:", err)
		return err
	}
	if updateResult.MatchedCount == 0 {
		logger.Warning("No documents matched the filter for soft delete:", filter)
		return Err.NotFound()
	}
	if updateResult.ModifiedCount == 0 {
		logger.Warning("No documents were modified by the soft delete:", update)
		return Err.NotModified()
	}

	return nil
}
func (m mongoType) SoftDeleteMany(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	update := bson.M{"$set": bson.M{"deleted_at": time.Now()}}
	updateResult, err := m.from(model).UpdateMany(ctx, filter, update)
	if err != nil {
		logger.Warning("Failed to update documents:", err)
		return err
	}
	if updateResult.MatchedCount == 0 {
		logger.Warning("No documents matched the filter for update:", filter)
		return Err.NotFound()
	}
	if updateResult.ModifiedCount == 0 {
		logger.Warning("No documents were modified by the update:", model)
		return Err.NotModified()
	}

	return nil
}

func (m mongoType) PermanentDeleteOne(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	deleteResult, err := m.from(model).DeleteOne(ctx, filter)
	if err != nil {
		logger.Error("Failed to delete document:", err)
		return err
	}
	if deleteResult.DeletedCount == 0 {
		logger.Warning("No documents matched the filter for delete:", filter)
		return Err.NotFound()
	}

	return nil
}
func (m mongoType) PermanentDeleteMany(filter any, model ModelInterface) error {
	ctx, cancel := m.Context()
	defer cancel()

	deleteResult, err := m.from(model).DeleteMany(ctx, filter)
	if err != nil {
		logger.Error("Failed to delete documents:", err)
		return err
	}
	if deleteResult.DeletedCount == 0 {
		logger.Warning("No documents matched the filter for delete:", filter)
		return Err.NotFound()
	}

	return nil
}

// NextSequence atomically increments and returns a named sequence counter stored in 'counters' collection.
func (m mongoType) NextSequence(name string) (int64, error) {
	ctx, cancel := m.Context()
	defer cancel()

	coll := m.db.Collection("counters")
	// use FindOneAndUpdate with upsert
	filter := bson.M{"_id": name}
	update := bson.M{"$inc": bson.M{"seq": 1}}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)

	var res struct {
		ID  string `bson:"_id"`
		Seq int64  `bson:"seq"`
	}

	err := coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&res)
	if err != nil {
		// If the document was upserted and driver returned ErrNoDocuments, fetch it
		if err == mongo.ErrNoDocuments {
			doc := coll.FindOne(ctx, filter)
			if doc.Err() != nil {
				return 0, doc.Err()
			}
			if err := doc.Decode(&res); err != nil {
				return 0, err
			}
			return res.Seq, nil
		}
		return 0, err
	}
	return res.Seq, nil
}
