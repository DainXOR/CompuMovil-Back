package user

import (
	"errors"

	"github.com/DainXOR/CompuMovil-Back/internal/db"
)

type Preferences struct {
	Theme         string `json:"theme" bson:"theme"`
	Notifications bool   `json:"notifications" bson:"notifications"`
	Sound         bool   `json:"sound" bson:"sound"`
	Vibration     bool   `json:"vibration" bson:"vibration"`
	DataSaver     bool   `json:"data_saver" bson:"data_saver"`
	AutoImages    bool   `json:"auto_images" bson:"auto_images"`
}

type DBModel struct {
	ID          db.OID      `json:"id" bson:"_id,omitempty"`
	Name        string      `json:"name" bson:"name"`
	Email       string      `json:"email" bson:"email"`
	Preferences Preferences `json:"preferences" bson:"preferences"`
	CreatedAt   db.DateTime `json:"created_at" bson:"created_at"`
	UpdatedAt   db.DateTime `json:"updated_at" bson:"updated_at"`
	DeletedAt   db.DateTime `json:"deleted_at" bson:"deleted_at"`
}

type CreateModel struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required"`
}

// ToDB maps all fields, sets timestamps. Returns error if required fields are missing.
func (req CreateModel) ToDB() (DBModel, error) {
	if req.Name == "" {
		return DBModel{}, errors.New("name is required")
	}
	if req.Email == "" {
		return DBModel{}, errors.New("email is required")
	}

	now := db.Time.Now()
	return DBModel{
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: now,
		UpdatedAt: now,
		DeletedAt: db.Time.Zero(),
	}, nil
}

// ToPatch maps only non-zero fields. Missing fields are ignored (not zeroed in db).
func (req CreateModel) ToPatch() DBModel {
	return DBModel{
		Name:  req.Name,
		Email: req.Email,
	}
}

func (a DBModel) IsZero() bool {
	return a.ID == (db.OID{})
}

func (DBModel) TableName() string {
	return "users"
}

var _ db.ModelInterface = (*DBModel)(nil)
