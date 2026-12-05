package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/jobs"
	"app/models"
	"app/tests"
)

func TestProcessingDemoJobsCountsThem(t *testing.T) {
	client := tests.New(t)

	client.Attempt(jobs.ProcessDemoJob{}).AssertSucceeded()
	client.Attempt(jobs.ProcessDemoJob{}).AssertSucceeded()

	client.AssertDatabaseHas("counters", db.Values{"name": models.JobsProcessed, "value": 2})
}
