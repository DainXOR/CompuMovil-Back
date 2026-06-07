package restaurant

import (
	"errors"

	"github.com/DainXOR/CompuMovil-Back/internal/domains/dish"
	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/reflex"
)

type Service struct {
	repo          *Repository
	dishesService *dish.Service
}

func NewService(repo *Repository, dishesService *dish.Service) *Service {
	return &Service{
		repo:          repo,
		dishesService: dishesService,
	}
}

func (s *Service) Create(req CreateModel) (*DBModel, error) {
	if req.Name == "" {
		return nil, errors.New("name required")
	}
	if req.Category == "" {
		return nil, errors.New("category required")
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
func (s *Service) GetMenu(id string, filterValues map[string][]string) ([]dish.DBModel, error) {
	return s.dishesService.GetByRestaurantID(id, filterValues)
}
