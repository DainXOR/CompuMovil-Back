package restaurant

import (
	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/collections"
)

type Repository struct {
	db *db.Manager
}

func NewRepository(db *db.Manager) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(createModel CreateModel) (*DBModel, error) {
	dbModel := createModel.ToDB()
	result := r.db.InsertOne(dbModel)
	if result.IsErr() {
		logger.Error("Could not create new document in db:", result.Error())
		return nil, result.Error()
	}

	dbModel.ID = result.Value()
	return &dbModel, nil
}

func (r *Repository) GetByID(id string) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Error("Invalid restaurand id ", id)
		return nil, err
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	result := r.db.FindOne(filter, DBModel{})

	if result.IsErr() {
		return nil, result.Error()
	}

	restaurant := result.Value().(DBModel)

	return &restaurant, nil
}
func (r *Repository) GetAll(filterValues map[string][]string) ([]DBModel, error) {
	filter := db.Filter.Create(filterValues)
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	result := r.db.FindAll(filter, DBModel{})

	if result.IsErr() {
		return nil, result.Error()
	}

	restaurants := collections.Map(result.Value(), db.InterfaceTo[DBModel])
	logger.Debug("Retrieved", len(restaurants), "students from database")
	return restaurants, nil
}

func (r *Repository) UpdateRating(id string, newScore float64) error {
	//restaurant, err := r.GetByID(id)
	//if err != nil {
	//	return err
	//}

	//updated := (restaurant.Rating*99 + newScore) / 100

	oid, err := db.ID.ToDB(id)
	if err != nil {
		return err
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	return r.db.PatchOne(filter, &DBModel{Rating: newScore})
}
