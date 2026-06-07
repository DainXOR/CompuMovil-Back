package cart

import (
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

func (s *Service) UpdateByID(id string, body CreateModel) (*DBModel, error) {
	_, err := s.repo.UpdateByID(id, body)
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}
func (s *Service) PatchByID(id string, body CreateModel) (*DBModel, error) {
	_, err := s.repo.PatchByID(id, body)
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
