package service

import (
	"context"
	"errors"
	"time"

	"go-subscription-aggregator/internal/model"
	"go-subscription-aggregator/internal/repository"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(r *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: r}
}

func (s *SubscriptionService) Create(ctx context.Context, m *model.Subscription) (*model.Subscription, error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.Price < 0 {
		return nil, errors.New("price must be >= 0")
	}
	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, m.ID)
}

func (s *SubscriptionService) Get(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	return s.repo.Get(ctx, id)
}
func (s *SubscriptionService) Update(ctx context.Context, m *model.Subscription) (*model.Subscription, error) {
	if m.Price < 0 {
		return nil, errors.New("price must be >= 0")
	}
	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	return s.repo.Get(ctx, m.ID)
}
func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, p repository.ListParams) ([]model.Subscription, int, error) {
	return s.repo.List(ctx, p)
}

func (s *SubscriptionService) TotalCost(ctx context.Context, periodStart, periodEnd time.Time, userID *uuid.UUID, serviceName *string) (months int, total int, err error) {

	params := repository.ListParams{UserID: userID, ServiceName: serviceName}
	items, _, err := s.repo.List(ctx, params)
	if err != nil {
		return
	}

	ps := time.Date(periodStart.Year(), periodStart.Month(), 1, 0, 0, 0, 0, time.UTC)
	pe := time.Date(periodEnd.Year(), periodEnd.Month(), 1, 0, 0, 0, 0, time.UTC)
	if pe.Before(ps) {
		err = errors.New("period_end before period_start")
		return
	}

	cur := ps
	for !cur.After(pe) {
		months++
		for _, sub := range items {
			active := (sub.StartMonth.Before(cur) || sub.StartMonth.Equal(cur)) && (sub.EndMonth == nil || !sub.EndMonth.Before(cur))
			if active {
				total += sub.Price
			}
		}
		cur = cur.AddDate(0, 1, 0)
	}
	return
}
