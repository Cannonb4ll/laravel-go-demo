package commands

import (
	"context"

	"go.laravel.com/console"

	"app/models"
)

// Heartbeat records that the scheduler is running.
type Heartbeat struct{}

func (*Heartbeat) Name() string        { return "demo:heartbeat" }
func (*Heartbeat) Description() string { return "Record that the scheduler is running" }

func (*Heartbeat) Run(ctx context.Context, c *console.Console) error {
	counter, err := models.BumpCounter(ctx, models.Heartbeats)
	if err != nil {
		return err
	}

	c.Successf("Heartbeat #%d recorded.", counter.Value)

	return nil
}
