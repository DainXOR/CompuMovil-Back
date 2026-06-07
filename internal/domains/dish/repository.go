package dish

import (
	"errors"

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
	dbModel, err := createModel.ToDB()
	if err != nil {
		logger.Error("Could not convert request model into insert model")
		return nil, errors.New("Could not convert request model into insert model")
	}

	result := r.db.InsertOne(dbModel)
	if result.IsErr() {
		logger.Error("Could not create new document in db:", result.Error())
		return nil, result.Error()
	}

	dbModel.ID = result.Value()
	return dbModel, nil
}

func (r *Repository) GetByID(id string) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Error("Invalid dish id ", id)
		return nil, err
	}

	result := r.db.FindOne(db.Filter.ID(oid), DBModel{})

	if result.IsErr() {
		return nil, result.Error()
	}

	restaurant := result.Value().(*DBModel)

	return restaurant, nil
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
func (r *Repository) GetByRestaurantID(id string, filterValues map[string][]string) ([]DBModel, error) {
	filterValues["id_restaurant"] = append(filterValues["id_restaurant"], id)
	return r.GetAll(filterValues)
}

func (r *Repository) PatchByID(id string, createModel CreateModel) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Error("Invalid dish id ", id)
		return nil, err
	}

	dbModel, err := createModel.ToDB()
	if err != nil {
		logger.Error("Could not convert request model into insert model")
		return nil, errors.New("Could not convert request model into insert model")
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))

	err = r.db.PatchOne(filter, dbModel)
	if err != nil {
		logger.Error("Could not create new document in db:", err)
		return nil, err
	}

	dbModel.ID = oid
	return dbModel, nil
}

func (r *Repository) UpdateRating(id string, newScore float64) (*DBModel, error) {
	//dish, err := r.GetByID(id)
	//if err != nil {
	//	return err
	//}

	// updated := (dish.Rating*99 + newScore) / 100

	oid, err := db.ID.ToDB(id)
	if err != nil {
		return nil, err
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	model := DBModel{Rating: newScore}
	if err := r.db.PatchOne(filter, &model); err != nil {
		return nil, err
	}
	model.ID = oid
	return &model, nil
}
