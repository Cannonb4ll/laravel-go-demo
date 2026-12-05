package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestTheHeartbeatCommandRecordsAHeartbeat(t *testing.T) {
	client := tests.New(t)

	client.Command("demo:heartbeat").
		AssertSuccessful().
		AssertErrorOutputContains("Heartbeat #1 recorded.")

	client.AssertDatabaseHas("counters", db.Values{"name": models.Heartbeats, "value": 1})
}
