package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	Visits        = "visits"
	Heartbeats    = "heartbeats"
	JobsProcessed = "jobs_processed"
)

type Counter struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Value     int64     `json:"value" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FindCounter returns the named counter, or a zero counter when it has never been bumped.
func FindCounter(ctx context.Context, name string) (Counter, error) {
	counter, err := model.Query[Counter]().WhereEq("name", name).First(ctx)
	if db.IsNotFound(err) {
		return Counter{Name: name}, nil
	}

	return counter, err
}

// BumpCounter adds one to the named counter, creating it on first use.
func BumpCounter(ctx context.Context, name string) (Counter, error) {
	counter, _, err := model.FirstOrCreate[Counter](ctx, db.Values{"name": name}, nil)
	if err != nil {
		return counter, err
	}

	err = model.Increment(ctx, &counter, "value", 1)

	return counter, err
}

// LastBumpedAt returns when the counter last changed, or nil when it has never been bumped.
func (c Counter) LastBumpedAt() *time.Time {
	if c.ID == 0 {
		return nil
	}

	return &c.UpdatedAt
}
