package jobs

import (
	"context"

	"app/models"
)

type ProcessDemoJob struct{}

func (ProcessDemoJob) Handle(ctx context.Context) error {
	_, err := models.BumpCounter(ctx, models.JobsProcessed)

	return err
}
