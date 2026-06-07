package order

import (
	"errors"

	"github.com/DainXOR/CompuMovil-Back/internal/db"
	"github.com/DainXOR/CompuMovil-Back/internal/domains/dish"
	"github.com/DainXOR/CompuMovil-Back/internal/domains/restaurant"
	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/reflex"
)

type Service struct {
	repo       *Repository
	dish       *dish.Service
	restaurant *restaurant.Service
}

func NewService(repo *Repository, dishService *dish.Service, restaurantService *restaurant.Service) *Service {
	return &Service{
		repo:       repo,
		dish:       dishService,
		restaurant: restaurantService,
	}
}

func (s *Service) Create(req CreateModel) (*DBModel, error) {
	extraInfo := make(map[string]any, len(req.Items))

	for i := 0; i < len(req.Items); i++ {
		item := req.Items[i]
		dish, err := s.dish.GetByID(item.DishID)

		if err != nil {
			return nil, err
		}

		extraInfo[item.DishID] = map[string]any{
			"dish_name":      dish.Name,
			"unit_price_cop": dish.PriceCOP,
		}
	}

	model, err := req.ToDB(extraInfo)
	if err != nil {
		return nil, err
	}

	// set defaults and generated fields
	model.PaymentMethod = "cash_on_pickup"
	model.PlacedAt = db.Time.Now()

	// resolve restaurant name
	rest, err := s.restaurant.GetByID(req.RestaurantID)
	if err == nil {
		model.RestaurantName = rest.Name
	}

	// generate sequential order number
	seq, err := s.repo.GenerateOrderNumber()
	if err == nil {
		model.Number = int(seq)
	}

	res, err := s.repo.Create(model)
	if err != nil {
		logger.Error("Model not inserted:", reflex.StructToTagString(res, "json"))
		return nil, err
	}

	return res, nil
}

func (s *Service) GetByID(id string) (*DBModel, error) {
	return s.repo.GetByID(id)
}
func (s *Service) GetAll(filterValues map[string][]string) ([]DBModel, error) {
	return s.repo.GetAll(filterValues)
}

func (s *Service) GetByRestaurantID(idRestaurant string, filterValues map[string][]string) ([]DBModel, error) {
	if filterValues == nil {
		filterValues = make(map[string][]string)
	}
	filterValues["id_restaurant"] = []string{idRestaurant}
	return s.repo.GetAll(filterValues)
}

func (s *Service) UpdateStatusByID(id string, body Status) (*DBModel, error) {
	_, err := s.repo.UpdateStatus(id, body)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}
func (s *Service) UpdateRatingByID(id string, body Rating) (*DBModel, error) {
	// ensure order exists and is not already rated
	ord, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if ord.Rating != nil {
		return nil, errors.New("order already rated")
	}

	// update restaurant aggregate rating
	rest, err := s.restaurant.GetByID(ord.RestaurantID.Hex())
	if err != nil {
		return nil, err
	}
	body.RestaurantScore = int((rest.Rating*99 + float64(body.RestaurantScore)) / 100)

	// update dish ratings
	for _, item := range body.ItemRatings {
		dishModel, err := s.dish.GetByID(item.DishID.Hex())
		if err != nil {
			return nil, err
		}

		dishModel.Rating = (dishModel.Rating*99 + float64(item.Score)) / 100
		s.dish.UpdateRatingByID(dishModel.ID.Hex(), float32(dishModel.Rating))
	}

	_, err = s.repo.UpdateRating(id, body)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *Service) DeleteByID(id string) (*DBModel, error) {
	model, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	_, err = s.DeleteByID(id)
	if err != nil {
		return nil, err
	}

	return model, nil
}
func (s *Service) DeletePermanentByID(id string) (*DBModel, error) {
	model, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	_, err = s.DeletePermanentByID(id)
	if err != nil {
		return nil, err
	}

	return model, nil
}
