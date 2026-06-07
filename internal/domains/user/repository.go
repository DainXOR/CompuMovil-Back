package user

import (
	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/collections"
)

type Repository struct {
	db *db.Manager
}

func NewRepository(db *db.Manager) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(createModel CreateModel) (*DBModel, error) {
	dbModel, err := createModel.ToDB()
	if err != nil {
		return nil, err
	}

	result := r.db.InsertOne(dbModel)
	if result.IsErr() {
		logger.Error("Could not create user in db:", result.Error())
		return nil, result.Error()
	}
	dbModel.ID = result.Value()
	return &dbModel, nil
}

func (r *Repository) GetByID(id string) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Error("Invalid user id:", id)
		return nil, err
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	result := r.db.FindOne(filter, DBModel{})
	if result.IsErr() {
		return nil, result.Error()
	}
	return result.Value().(*DBModel), nil
}

func (r *Repository) GetAll(filterValues map[string][]string) ([]DBModel, error) {
	filter := db.Filter.Create(filterValues)
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	result := r.db.FindAll(filter, DBModel{})
	if result.IsErr() {
		return nil, result.Error()
	}
	return collections.Map(result.Value(), db.InterfaceTo[DBModel]), nil
}

func (r *Repository) PatchByID(id string, body CreateModel) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		return nil, err
	}

	model := body.ToPatch()

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	if err := r.db.PatchOne(filter, &model); err != nil {
		return nil, err
	}

	model.ID = oid
	return &model, nil
}

func (r *Repository) UpdatePreferences(id string, prefs Preferences) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		return nil, err
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	model := DBModel{Preferences: prefs}
	if err := r.db.PatchOne(filter, &model); err != nil {
		return nil, err
	}
	model.ID = oid
	return &model, nil
}
