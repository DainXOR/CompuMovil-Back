package cart

import (
	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/collections"
	"github.com/DainXOR/go-utils/httpx"
	"github.com/DainXOR/go-utils/reflex"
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
	logger.Debug("Retrieved", len(restaurants), "items from database")
	return restaurants, nil
}
func (r *Repository) GetByRestaurantID(id string, filterValues map[string][]string) ([]DBModel, error) {
	filterValues["id_restaurant"] = append(filterValues["id_restaurant"], id)
	return r.GetAll(filterValues)
}

func (r *Repository) UpdateByID(id string, body CreateModel) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Warning("Failed to convert ID to ObjectID: ", err)
		httpErr := httpx.Error(
			httpx.C400().UnprocessableEntity(),
			"Invalid value",
			"Invalid ID format: "+err.Error(),
			"Cart ID: "+id,
		)
		return nil, &httpErr
	}

	model := body.ToDB()
	if model == nil {
		logger.Warning("Failed to convert some field to ObjectID: ", err)
		httpErr := httpx.Error(
			httpx.C400().UnprocessableEntity(),
			"Invalid value",
			"Fields received: "+reflex.StructToTagString(body, "json"),
			"Cart ID: "+id,
		)
		return nil, &httpErr
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())
	err = r.db.UpdateOne(filter, model)

	if err != nil {
		logger.Warning("Failed to update cart in database: ", err)
		var httpErr httpx.HttpError

		switch err {
		case db.Err.NotFound():
			httpErr = httpx.ErrorNotFound(
				"Cart not found",
				"Cart with ID "+id+" not found",
			)

		default:
			httpErr = httpx.ErrorInternal(
				"Failed to update cart",
				err.Error(),
				"Cart ID: "+id,
			)
		}
		return nil, &httpErr
	}

	model.ID = oid
	return model, nil
}

func (r *Repository) PatchByID(id string, body CreateModel) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Warning("Failed to convert ID to ObjectID: ", err)
		httpErr := httpx.Error(
			httpx.C400().UnprocessableEntity(),
			"Invalid value",
			"Invalid ID format: "+err.Error(),
			"Cart ID: "+id,
		)
		return nil, &httpErr
	}

	model := body.ToDB()
	if model == nil {
		logger.Warning("Failed to convert some field to ObjectID: ", err)
		httpErr := httpx.Error(
			httpx.C400().UnprocessableEntity(),
			"Invalid value",
			"Fields received: "+reflex.StructToTagString(body, "json"),
			"Cart ID: "+id,
		)
		return nil, &httpErr
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())
	err = r.db.PatchOne(filter, model)

	if err != nil {
		logger.Warning("Failed to patch cart in database: ", err)
		var httpErr httpx.HttpError

		switch err {
		case db.Err.NotFound():
			httpErr = httpx.ErrorNotFound(
				"Cart not found",
				"Cart with ID "+id+" not found",
			)

		default:
			httpErr = httpx.ErrorInternal(
				"Failed to update cart",
				err.Error(),
				"Cart ID: "+id,
			)
		}
		return nil, &httpErr
	}

	model.ID = oid
	return model, nil
}

func (r *Repository) DeleteByID(id string) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Warning("Failed to convert ID to ObjectID: ", err)
		httpErr := httpx.Error(
			httpx.C400().UnprocessableEntity(),
			"Invalid value",
			"Invalid ID format: "+err.Error(),
			"Cart ID: "+id,
		)
		return nil, &httpErr
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())
	err = r.db.SoftDeleteOne(filter, DBModel{})
	if err != nil {
		logger.Warning("Failed to delete alert in database: ", err)
		var httpErr httpx.HttpError

		switch err {
		case db.Err.NotFound():
			httpErr = httpx.ErrorNotFound(
				"Cart not found or marked as deleted",
				"Cart with ID "+id+" not found",
			)

		case db.Err.NotModified():
			httpErr = httpx.Error(
				httpx.C400().PreconditionFailed(),
				"Cart was already marked as deleted",
				"Cart ID: "+id,
			)

		default:
			httpErr = httpx.ErrorInternal(
				"Failed to delete cart",
				err.Error(),
				"Cart ID: "+id,
			)
		}

		return nil, &httpErr
	}
	model := DBModel{ID: oid}
	return &model, nil
}

func (r *Repository) DeletePermanentByID(id string) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Warning("Failed to convert ID to ObjectID: ", err)
		httpErr := httpx.Error(
			httpx.C400().UnprocessableEntity(),
			"Invalid value",
			"Invalid ID format: "+err.Error(),
			"Cart ID: "+id,
		)
		return nil, &httpErr
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.Deleted())
	err = r.db.PermanentDeleteOne(filter, DBModel{})
	if err != nil {
		logger.Warning("Failed to delete alert in database: ", err)
		var httpErr httpx.HttpError

		switch err {
		case db.Err.NotFound():
			httpErr = httpx.ErrorNotFound(
				"Cart not found or not marked as deleted",
				"Cart with ID "+id+" not found",
			)

		case db.Err.NotModified():
			httpErr = httpx.Error(
				httpx.C400().PreconditionFailed(),
				"Cart was not marked as deleted",
				"Cart ID: "+id,
			)

		default:
			httpErr = httpx.ErrorInternal(
				"Failed to delete cart",
				err.Error(),
				"Cart ID: "+id,
			)
		}

		return nil, &httpErr
	}

	model := DBModel{ID: oid}
	return &model, nil
}
