package cart

import (
	"github.com/DainXOR/CompuMovil-Back/internal/db"
)

type DBModel struct {
	ID           db.OID   `json:"id" bson:"_id,omitempty"`
	IDRestaurant db.OID   `json:"id_restaurant" bson:"id_restaurant"`
	IDDish       db.OID   `json:"id_dish" bson:"id_dish"`
	LabelSize    string   `json:"label_size" bson:"label_size"`
	Quantity     int      `json:"quantity" bson:"quantity"`
	Extras       []string `json:"extras" bson:"extras"`
	UnitPriceCOP int      `json:"unit_price_cop" bson:"unit_price_cop"`

	CreatedAt db.DateTime `json:"created_at,omitempty" bson:"created_at,omitempty"`
	UpdatedAt db.DateTime `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
	DeletedAt db.DateTime `json:"deleted_at" bson:"deleted_at"`
}

type CreateModel struct {
	IDRestaurant string   `json:"id_restaurant" binding:"required"`
	IDDish       string   `json:"id_dish" binding:"required"`
	LabelSize    string   `json:"label_size" binding:"required"`
	Quantity     int      `json:"quantity" binding:"required"`
	UnitPriceCOP int      `json:"unit_price_cop" binding:"required"`
	Extras       []string `json:"extras"`
}

func (req CreateModel) ToDB() *DBModel {
	now := db.Time.Now()
	model := DBModel{
		LabelSize:    req.LabelSize,
		Quantity:     req.Quantity,
		Extras:       req.Extras,
		UnitPriceCOP: req.UnitPriceCOP,

		CreatedAt: now,
		UpdatedAt: now,
		DeletedAt: db.Time.Zero(),
	}

	if db.ID.Ensure(req.IDRestaurant, &model.IDRestaurant, "IDRestaurant") &&
		db.ID.Ensure(req.IDDish, &model.IDDish, "IDDish") {
		return nil
	}

	return &model
}

func (a DBModel) IsZero() bool {
	t := len(a.Extras) == 0
	zero := DBModel{}
	t2 := a.ID == zero.ID &&
		a.IDRestaurant == zero.IDRestaurant &&
		a.IDDish == zero.IDDish &&
		a.LabelSize == zero.LabelSize &&
		a.Quantity == zero.Quantity &&
		a.CreatedAt.Equal(db.Time.Zero()) &&
		a.UpdatedAt.Equal(db.Time.Zero()) &&
		a.DeletedAt.Equal(db.Time.Zero())

	return t && t2
}

func (DBModel) TableName() string {
	return "cart"
}

var _ db.ModelInterface = (*DBModel)(nil)
