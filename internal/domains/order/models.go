package order

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/go-logger"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPlaced    Status = "placed"
	StatusPreparing Status = "preparing"
	StatusReady     Status = "ready"
	StatusDelivered Status = "delivered"
	StatusCancelled Status = "cancelled"
)

// OrderItem is a snapshot of a dish at order time
type OrderItem struct {
	DishID       db.OID   `json:"id_dish" bson:"id_dish"`
	DishName     string   `json:"dish_name" bson:"dish_name"`
	UnitPriceCOP int      `json:"unit_price_cop" bson:"unit_price_cop"`
	LabelSize    string   `json:"label_size" bson:"label_size"`
	Quantity     int      `json:"quantity" bson:"quantity"`
	Extras       []string `json:"extras" bson:"extras"`
}

type ItemRating struct {
	DishID db.OID `json:"id_dish" bson:"id_dish"`
	Score  int    `json:"score" bson:"score"` // 1-5
}

// Rating is embedded in Order — nil means not yet rated
type Rating struct {
	RestaurantScore int          `json:"restaurant_score" bson:"restaurant_score"`
	ItemRatings     []ItemRating `json:"item_ratings" bson:"item_ratings"`
	RatedAt         db.DateTime  `json:"rated_at" bson:"rated_at"`
}

type DBModel struct {
	ID             db.OID      `json:"id" bson:"_id,omitempty"`
	UserID         db.OID      `json:"id_user" bson:"id_user"`
	RestaurantID   db.OID      `json:"id_restaurant" bson:"id_restaurant"`
	Number         int         `json:"number" bson:"number"`
	Items          []OrderItem `json:"items" bson:"items"`
	Status         Status      `json:"status" bson:"status"`
	TotalCOP       int         `json:"total_cop" bson:"total_cop"`
	Rating         *Rating     `json:"rating,omitempty" bson:"rating,omitempty"`
	PlacedAt       db.DateTime `json:"placed_at" bson:"placed_at"`
	PaymentMethod  string      `json:"payment_method" bson:"payment_method"`
	RestaurantName string      `json:"restaurant_name" bson:"restaurant_name"`
	CreatedAt      db.DateTime `json:"created_at" bson:"created_at"`
	UpdatedAt      db.DateTime `json:"updated_at" bson:"updated_at"`
	DeletedAt      db.DateTime `json:"deleted_at" bson:"deleted_at"`
}

// ItemInput is how the client describes each item in the order request
type ItemInput struct {
	DishID    string   `json:"id_dish" binding:"required"`
	LabelSize string   `json:"label_size"`
	Quantity  int      `json:"quantity" binding:"required"`
	Extras    []string `json:"extras"`
	// UnitPriceCOP intentionally not from client — resolved via extras map
}

// CreateModel — fields accepted on order creation
type CreateModel struct {
	UserID       string      `json:"id_user"`
	RestaurantID string      `json:"id_restaurant" binding:"required"`
	Items        []ItemInput `json:"items" binding:"required"`
}

// PatchModel — only status can be patched by normal flow
type PatchModel struct {
	Status Status `json:"status,omitempty" bson:"status,omitempty"`
}

// CreateRatingModel — payload for rating an order
type CreateRatingModel struct {
	RestaurantScore int               `json:"restaurant_score" binding:"required"`
	ItemRatings     []ItemRatingInput `json:"item_ratings"`
}

type ItemRatingInput struct {
	DishID string `json:"id_dish" binding:"required"`
	Score  int    `json:"score" binding:"required"`
}

// ToDB builds a full DBModel for insertion.
// extras: map[dishID]map[fieldName]value — service resolves dish info before calling this.
// Required extra fields per dish: "dish_name" (string), "unit_price_cop" (int).
func (req CreateModel) ToDB(extras map[string]any) (*DBModel, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("items cannot be empty")
	}

	model := &DBModel{
		Status:    StatusDraft,
		CreatedAt: db.Time.Now(),
		UpdatedAt: db.Time.Now(),
		DeletedAt: db.Time.Zero(),
	}

	if !db.ID.Ensure(req.UserID, &model.UserID, "UserID") {
		logger.Error("Failed to parse UserID")
		return nil, errors.New("invalid id_user format")
	}
	if !db.ID.Ensure(req.RestaurantID, &model.RestaurantID, "RestaurantID") {
		logger.Error("Failed to parse RestaurantID")
		return nil, errors.New("invalid id_restaurant format")
	}

	total := 0
	items := make([]OrderItem, 0, len(req.Items))

	for _, input := range req.Items {
		if input.DishID == "" {
			return nil, errors.New("each item must have an id_dish")
		}
		if input.Quantity <= 0 {
			return nil, fmt.Errorf("invalid quantity for dish %s", input.DishID)
		}

		dishName, unitPrice, err := resolveDishExtras(input.DishID, extras)
		if err != nil {
			return nil, err
		}

		var dishOID db.OID
		if !db.ID.Ensure(input.DishID, &dishOID, "DishID") {
			return nil, fmt.Errorf("invalid id_dish format: %s", input.DishID)
		}

		items = append(items, OrderItem{
			DishID:       dishOID,
			DishName:     dishName,
			UnitPriceCOP: unitPrice,
			LabelSize:    input.LabelSize,
			Quantity:     input.Quantity,
			Extras:       input.Extras,
		})
		total += unitPrice * input.Quantity
	}

	model.Items = items
	model.TotalCOP = total
	return model, nil
}

// ToPatch returns only the fields to be patched.
func (req PatchModel) ToPatch() PatchModel {
	return req
}

// ToDB builds a Rating for embedding into an Order.
func (req CreateRatingModel) ToDB() (*Rating, error) {
	if req.RestaurantScore < 1 || req.RestaurantScore > 5 {
		return nil, errors.New("restaurant_score must be between 1 and 5")
	}

	itemRatings := make([]ItemRating, 0, len(req.ItemRatings))
	for _, ir := range req.ItemRatings {
		if ir.Score < 1 || ir.Score > 5 {
			return nil, fmt.Errorf("score for dish %s must be between 1 and 5", ir.DishID)
		}
		var dishOID db.OID
		if !db.ID.Ensure(ir.DishID, &dishOID, "DishID") {
			return nil, fmt.Errorf("invalid id_dish format: %s", ir.DishID)
		}
		itemRatings = append(itemRatings, ItemRating{DishID: dishOID, Score: ir.Score})
	}

	return &Rating{
		RestaurantScore: req.RestaurantScore,
		ItemRatings:     itemRatings,
		RatedAt:         db.Time.Now(),
	}, nil
}

// resolveDishExtras pulls dish_name and unit_price_cop from the extras map for a given dish ID.
// Expected structure: extras[dishID] = map[string]any{"dish_name": string, "unit_price_cop": int}
func resolveDishExtras(dishID string, extras map[string]any) (string, int, error) {
	raw, ok := extras[dishID]
	if !ok {
		return "", 0, fmt.Errorf("missing extras for dish %s", dishID)
	}
	dishMap, ok := raw.(map[string]any)
	if !ok {
		return "", 0, fmt.Errorf("extras for dish %s must be a map", dishID)
	}

	nameRaw, ok := dishMap["dish_name"]
	if !ok {
		return "", 0, fmt.Errorf("missing dish_name in extras for dish %s", dishID)
	}
	name, ok := nameRaw.(string)
	if !ok {
		return "", 0, fmt.Errorf("dish_name for dish %s must be a string", dishID)
	}

	priceRaw, ok := dishMap["unit_price_cop"]
	if !ok {
		return "", 0, fmt.Errorf("missing unit_price_cop in extras for dish %s", dishID)
	}
	price, ok := priceRaw.(int)
	if !ok {
		return "", 0, fmt.Errorf("unit_price_cop for dish %s must be an int", dishID)
	}

	return name, price, nil
}

func (a DBModel) IsZero() bool {
	return reflect.DeepEqual(a, DBModel{})
}

func (DBModel) TableName() string {
	return "orders"
}

var _ db.ModelInterface = (*DBModel)(nil)
