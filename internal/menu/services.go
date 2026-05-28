package menu

import (
	"errors"

	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/reflex"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(req CreateModel) (*DBModel, error) {
	if req.RestaurantID == "" {
		return nil, errors.New("restaurant id required")
	}
	if req.Name == "" {
		return nil, errors.New("name required")
	}
	if req.PriceCOP == 0 {
		return nil, errors.New("price required")
	}

	res, err := s.repo.Create(req)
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
func (s *Service) GetByRestaurantID(id string, filterValues map[string][]string) ([]DBModel, error) {
	return s.repo.GetByRestaurantID(id, filterValues)
}
func (s *Service) GetBySlugAndRestaurantID(slug string, idRestaurant string, filterValues map[string][]string) ([]DBModel, error) {
	filterValues["slug"] = append(filterValues["slug"], slug)
	filterValues["id_restaurant"] = append(filterValues["id_restaurant"], idRestaurant)
	return s.GetAll(filterValues)
}
