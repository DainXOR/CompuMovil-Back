package menu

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
	return dbModel, nil
}

func (r *Repository) GetByID(id string) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Error("Invalid menu id ", id)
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
func (r *Repository) GetBySlug(slug string, filterValues map[string][]string) ([]DBModel, error) {
	filterValues["slug"] = append(filterValues["slug"], slug)
	return r.GetAll(filterValues)
}
func (r *Repository) GetByRestaurantID(id string, filterValues map[string][]string) ([]DBModel, error) {
	filterValues["id_restaurant"] = append(filterValues["id_restaurant"], id)
	return r.GetAll(filterValues)
}
func (r *Repository) GetByRestaurantSlug(slug string, filterValues map[string][]string) ([]DBModel, error) {
	filterValues["slug_restaurant"] = append(filterValues["slug_restaurant"], slug)
	return r.GetAll(filterValues)
}

//GetByRestaurant(slug string)
//GetBySlug(restaurantSlug, foodSlug string)
