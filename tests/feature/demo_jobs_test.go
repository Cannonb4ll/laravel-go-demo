package feature_test

import (
	"testing"

	"go.laravel.com/queuetest"

	"app/jobs"
	"app/tests"
)

func TestDemoJobsArePushedOntoTheQueue(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.Post("/demo-jobs", nil).AssertRedirect("/")

	queued.AssertPushedTimes[jobs.ProcessDemoJob](1)
}

func TestQueueingADemoJobFlashesAToast(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)

	client.Post("/demo-jobs", nil).
		AssertRedirect("/").
		AssertInertia("Welcome").
		AssertFlash("toast", "Job queued. A queue worker will pick it up.")
}
