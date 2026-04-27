package service

import (
	"context"
	"errors"

	"github.com/example/stats-project/stats-service/internal/models"
	"github.com/example/stats-project/stats-service/internal/repository"
)




type StatsService struct {
	repo repository.Repository
}

func New(repo repository.Repository) *StatsService {
	return &StatsService{repo: repo}
}




func ParseAction(entity models.EntityType, metric string) (models.Action, error) {
	switch entity {
	case models.EntityPost:
		switch metric {
		case "view", "views":
			return models.ActionView, nil
		case "like", "likes":
			return models.ActionLike, nil
		case "comment", "comments":
			return models.ActionComment, nil
		default:
			return "", errors.New("post metric must be one of: view, like, comment")
		}
	case models.EntityPromo:
		switch metric {
		case "view", "views":
			return models.ActionView, nil
		case "click", "clicks":
			return models.ActionClick, nil
		case "comment", "comments":
			return models.ActionComment, nil
		default:
			return "", errors.New("promo metric must be one of: view, click, comment")
		}
	default:
		return "", errors.New("unknown entity type")
	}
}


func (s *StatsService) Counters(ctx context.Context, entity models.EntityType, id string) (repository.Counters, error) {
	if id == "" {
		return repository.Counters{}, errors.New("id is required")
	}
	return s.repo.Counters(ctx, entity, id)
}


func (s *StatsService) Dynamics(
	ctx context.Context,
	entity models.EntityType,
	id string,
	action models.Action,
) ([]repository.DailyPoint, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	return s.repo.Dynamics(ctx, entity, id, action)
}


func (s *StatsService) TopEntities(
	ctx context.Context,
	entity models.EntityType,
	metric string,
) ([]repository.TopEntry, error) {
	action, err := ParseAction(entity, metric)
	if err != nil {
		return nil, err
	}
	return s.repo.TopEntities(ctx, entity, action, 10)
}


func (s *StatsService) TopUsers(
	ctx context.Context,
	entity models.EntityType,
	metric string,
) ([]repository.TopEntry, error) {
	action, err := ParseAction(entity, metric)
	if err != nil {
		return nil, err
	}
	return s.repo.TopUsers(ctx, entity, action, 10)
}
