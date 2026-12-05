package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/models"
	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Welcome").
		AssertProp("laravelVersion", laravel.Version).
		AssertProp("visits", 1).
		AssertProp("heartbeats", 0).
		AssertProp("lastHeartbeatAt", nil).
		AssertProp("jobsProcessed", 0)
}

func TestFullPageLoadsCountAsVisits(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK()
	client.Get("/").AssertProp("visits", 2)
}

func TestInertiaReloadsDoNotCountAsVisits(t *testing.T) {
	client := tests.New(t)

	page := client.Get("/").AssertProp("visits", 1)

	page.ReloadOnly("visits", "jobsProcessed").AssertProp("visits", 1)
	page.Reload().AssertProp("visits", 1)
}

func TestThePageShowsTheLastHeartbeat(t *testing.T) {
	client := tests.New(t)

	heartbeat, err := models.BumpCounter(client.Context(), models.Heartbeats)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/").
		AssertProp("heartbeats", 1).
		AssertProp("lastHeartbeatAt", heartbeat.UpdatedAt)
}
