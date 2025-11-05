package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go-subscription-aggregator/internal/model"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type SubscriptionRepository struct{ DB *sqlx.DB }

func NewSubscriptionRepository(db *sqlx.DB) *SubscriptionRepository {
	return &SubscriptionRepository{DB: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, s *model.Subscription) error {
	query := `INSERT INTO subscriptions(id, service_name, price, user_id, start_month, end_month)
VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.DB.ExecContext(ctx, query, s.ID, s.ServiceName, s.Price, s.UserID, s.StartMonth, s.EndMonth)
	return err
}

func (r *SubscriptionRepository) Get(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	s := model.Subscription{}
	err := r.DB.GetContext(ctx, &s, `SELECT * FROM subscriptions WHERE id=$1`, id)
	return &s, err
}

func (r *SubscriptionRepository) Update(ctx context.Context, s *model.Subscription) error {
	query := `UPDATE subscriptions SET service_name=$2, price=$3, user_id=$4, start_month=$5, end_month=$6, updated_at=NOW() WHERE id=$1`
	_, err := r.DB.ExecContext(ctx, query, s.ID, s.ServiceName, s.Price, s.UserID, s.StartMonth, s.EndMonth)
	return err
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	return err
}

type ListParams struct {
	UserID      *uuid.UUID
	ServiceName *string
	ActiveOn    *time.Time
	Limit       int
	Offset      int
}

func (r *SubscriptionRepository) List(ctx context.Context, p ListParams) (items []model.Subscription, total int, err error) {
	w := []string{"1=1"}
	args := []any{}
	if p.UserID != nil {
		args = append(args, *p.UserID)
		w = append(w, "user_id=$"+itoa(len(args)))
	}
	if p.ServiceName != nil {
		args = append(args, *p.ServiceName)
		w = append(w, "service_name=$"+itoa(len(args)))
	}
	if p.ActiveOn != nil {
		// active if start_month <= active_on AND (end_month IS NULL OR end_month >= active_on)
		args = append(args, *p.ActiveOn)
		w = append(w, "start_month <= $"+itoa(len(args)))
		args = append(args, *p.ActiveOn)
		w = append(w, "(end_month IS NULL OR end_month >= $"+itoa(len(args))+")")
	}
	where := strings.Join(w, " AND ")

	countQ := "SELECT COUNT(1) FROM subscriptions WHERE " + where
	if err = r.DB.GetContext(ctx, &total, countQ, args...); err != nil {
		return
	}

	if p.Limit <= 0 {
		p.Limit = 50
	}
	listQ := "SELECT * FROM subscriptions WHERE " + where + " ORDER BY created_at DESC LIMIT $" + itoa(len(args)+1) + " OFFSET $" + itoa(len(args)+2)
	args = append(args, p.Limit, p.Offset)
	err = r.DB.SelectContext(ctx, &items, listQ, args...)
	return
}

func itoa(i int) string { return fmtInt(i) }
func fmtInt(i int) string {
	return strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(fmt.Sprintf("%d", i)), "+"), " ")
}
