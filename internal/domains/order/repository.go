package order

import (
	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/collections"
	"github.com/DainXOR/go-utils/httpx"
)

type Repository struct {
	db *db.Manager
}

func NewRepository(db *db.Manager) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(model *DBModel) (*DBModel, error) {
	result := r.db.InsertOne(model)
	if result.IsErr() {
		logger.Error("Could not create order in db:", result.Error())
		return nil, result.Error()
	}
	model.ID = result.Value()
	return model, nil
}

func (r *Repository) GetByID(id string) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		logger.Error("Invalid order id:", id)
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

func (r *Repository) UpdateStatus(id string, status Status) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		httpErr := httpx.Error(httpx.C400().UnprocessableEntity(), "Invalid ID", err.Error(), "Order ID: "+id)
		return nil, &httpErr
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())

	if err := r.db.PatchOne(filter, &DBModel{Status: status}); err != nil {
		switch err {
		case db.Err.NotFound():
			httpErr := httpx.ErrorNotFound("Order not found", "Order ID: "+id)
			return nil, &httpErr
		default:
			httpErr := httpx.ErrorInternal("Failed to update status", err.Error(), "Order ID: "+id)
			return nil, &httpErr
		}
	}
	return r.GetByID(id)
}

// AddRating sets the rating field — only called when rating is nil (not yet rated)
func (r *Repository) UpdateRating(id string, rating Rating) (*DBModel, error) {
	oid, err := db.ID.ToDB(id)
	if err != nil {
		httpErr := httpx.Error(httpx.C400().UnprocessableEntity(), "Invalid ID", err.Error(), "Order ID: "+id)
		return nil, &httpErr
	}

	filter := db.Filter.Empty()
	filter = db.Filter.AddPart(filter, db.Filter.ID(oid))
	filter = db.Filter.AddPart(filter, db.Filter.NotDeleted())
	if err := r.db.PatchOne(filter, &DBModel{Rating: &rating}); err != nil {
		switch err {
		case db.Err.NotFound():
			httpErr := httpx.ErrorNotFound("Order not found", "Order ID: "+id)
			return nil, &httpErr
		default:
			httpErr := httpx.ErrorInternal("Failed to save rating", err.Error(), "Order ID: "+id)
			return nil, &httpErr
		}
	}
	return r.GetByID(id)
}

// GenerateOrderNumber returns the next sequential order number.
func (r *Repository) GenerateOrderNumber() (int64, error) {
	return r.db.NextSequence("order_number")
}
