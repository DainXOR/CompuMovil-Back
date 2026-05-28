package menu

import (
	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/go-logger"
)

type SizeOption struct {
	ID         string  `json:"id" bson:"id"`
	Label      string  `json:"label" bson:"label"`
	Multiplier float64 `json:"multiplier" bson:"multiplier"`
}

type IngredientOption struct {
	ID       string `json:"id" bson:"id"`
	Label    string `json:"label" bson:"label"`
	ExtraCOP int    `json:"extraCop" bson:"extra_cop"`
}

type IngredientGroup struct {
	ID        string             `json:"id" bson:"id"`
	Title     string             `json:"title" bson:"title"`
	Required  bool               `json:"required" bson:"required"`
	MinSelect int                `json:"minSelect" bson:"min_select"`
	MaxSelect int                `json:"maxSelect" bson:"max_select"`
	Options   []IngredientOption `json:"options" bson:"options"`
}

type DBModel struct {
	ID   db.OID `json:"id" bson:"_id,omitempty"`
	Slug string `json:"slug" bson:"slug"`

	RestaurantID   db.OID `json:"id_restaurant" bson:"id_restaurant"`
	RestaurantSlug string `json:"slug_restaurant" bson:"slug_restaurant"`

	Name        string  `json:"name" bson:"name"`
	Description string  `json:"description" bson:"description"`
	PriceCOP    int     `json:"price_cop" bson:"price_cop"`
	Calories    int     `json:"calories" bson:"calories"`
	Rating      float64 `json:"rating" bson:"rating"`
	Image       string  `json:"image" bson:"image"`

	SizeOptions      []SizeOption      `json:"size_options" bson:"size_options"`
	IngredientGroups []IngredientGroup `json:"ingredient_groups" bson:"ingredient_groups"`

	CreatedAt db.DateTime `json:"created_at,omitempty" bson:"created_at,omitempty"`
	UpdatedAt db.DateTime `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
	DeletedAt db.DateTime `json:"deleted_at" bson:"deleted_at"`
}

type CreateModel struct {
	Slug string `json:"slug"`

	RestaurantID   string `json:"id_restaurant" binding:"required"`
	RestaurantSlug string `json:"slug_restaurant"`

	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	PriceCOP    int    `json:"price_op" binding:"required"`
	Calories    int    `json:"calories"`
	Image       string `json:"image"`

	SizeOptions      []SizeOption      `json:"size_options"`
	IngredientGroups []IngredientGroup `json:"ingredient_groups"`
}

func (req CreateModel) ToDB() *DBModel {
	now := db.Time.Now()
	model := DBModel{
		Slug:             req.Slug,
		RestaurantSlug:   req.RestaurantSlug,
		Name:             req.Name,
		PriceCOP:         req.PriceCOP,
		Calories:         req.Calories,
		Description:      req.Description,
		Image:            req.Image,
		SizeOptions:      req.SizeOptions,
		IngredientGroups: req.IngredientGroups,

		CreatedAt: now,
		UpdatedAt: now,
		DeletedAt: db.Time.Zero(),
	}

	if db.ID.Ensure(req.RestaurantID, &model.RestaurantID, "RestaurantID") {
		logger.Error("Failed to create OID from id", model.RestaurantID)
		return nil
	}

	return &model
}

func (a DBModel) IsZero() bool {
	t := len(a.SizeOptions) == 0 && len(a.IngredientGroups) == 0
	zero := DBModel{}
	t2 := a.ID == zero.ID &&
		a.Slug == zero.Slug &&
		a.RestaurantID == zero.RestaurantID &&
		a.RestaurantSlug == zero.RestaurantSlug &&
		a.Name == zero.Name &&
		a.Description == zero.Description &&
		a.PriceCOP == zero.PriceCOP &&
		a.Calories == zero.Calories &&
		a.Rating == zero.Rating &&
		a.Image == zero.Image &&
		a.CreatedAt == db.Time.Zero() &&
		a.UpdatedAt == db.Time.Zero() &&
		a.DeletedAt == db.Time.Zero()

	return t && t2
}

func (DBModel) TableName() string {
	return "restaurants"
}

var _ db.ModelInterface = (*DBModel)(nil)
