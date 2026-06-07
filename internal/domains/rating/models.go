package rating

import "github.com/DainXOR/CompuMovil-Back/internal/db"

type ItemRating struct {
	DishID db.OID `json:"id_dish" bson:"id_dish"`
	Score  int    `json:"score" bson:"score"` // 1-5
}

type Rating struct {
	RestaurantScore int          `json:"restaurant_score" bson:"restaurant_score"`
	ItemRatings     []ItemRating `json:"item_ratings" bson:"item_ratings"`
	RatedAt         db.DateTime  `json:"rated_at" bson:"rated_at"`
}

// Added to Order DBModel:
// Rating *Rating `json:"rating,omitempty" bson:"rating,omitempty"`
