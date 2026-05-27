package restaurant

import "github.com/DainXOR/CompuMovil-Back/internal/db"

type Location struct {
	Latitude  float64 `json:"latitude" bson:"latitude"`
	Longitude float64 `json:"longitude" bson:"longitude"`
	Label     string  `json:"label" bson:"label"`
}

type DBModel struct {
	ID       db.OID  `json:"id,omitempty" bson:"_id,omitempty"`
	Slug     string  `json:"slug" bson:"slug"`
	Name     string  `json:"nombre" bson:"nombre"`
	Category string  `json:"categoria" bson:"categoria"`
	Rating   float64 `json:"rating" bson:"rating"`
	Time     string  `json:"tiempo" bson:"tiempo"`
	Image    string  `json:"imagen" bson:"imagen"`

	Location Location `json:"location" bson:"location"`

	CreatedAt db.DateTime `json:"created_at,omitempty" bson:"created_at,omitempty"`
	UpdatedAt db.DateTime `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
	DeletedAt db.DateTime `json:"deleted_at" bson:"deleted_at"`
}

type CreateModel struct {
	Slug     string   `json:"slug" binding:"required"`
	Name     string   `json:"nombre" binding:"required"`
	Category string   `json:"categoria" binding:"required"`
	Rating   float64  `json:"rating"`
	Time     string   `json:"tiempo"`
	Image    string   `json:"imagen"`
	Location Location `json:"location"`
}

func (req CreateModel) ToDB() DBModel {
	now := db.Time.Now()

	return DBModel{
		Slug:     req.Slug,
		Name:     req.Name,
		Category: req.Category,
		Rating:   req.Rating,
		Time:     req.Time,
		Image:    req.Image,
		Location: req.Location,

		CreatedAt: now,
		UpdatedAt: now,
		DeletedAt: db.Time.Zero(),
	}
}

func (a DBModel) IsZero() bool {
	return a == (DBModel{})
}

func (DBModel) TableName() string {
	return "restaurants"
}

var _ db.ModelInterface = (*DBModel)(nil)
