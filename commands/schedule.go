package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("demo:heartbeat").EveryMinute()
	s.Command("inspire").Hourly()
}
