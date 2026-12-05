package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	visits, err := countVisit(r)
	if err != nil {
		return web.Fail(err)
	}

	heartbeats, err := models.FindCounter(r, models.Heartbeats)
	if err != nil {
		return web.Fail(err)
	}

	jobs, err := models.FindCounter(r, models.JobsProcessed)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Welcome", inertia.Props{
		"laravelVersion":  laravel.Version,
		"visits":          visits.Value,
		"heartbeats":      heartbeats.Value,
		"lastHeartbeatAt": heartbeats.LastBumpedAt(),
		"jobsProcessed":   jobs.Value,
	})
}

// Only full page loads count as visits, not Inertia navigations or polling...
func countVisit(r *web.Request) (models.Counter, error) {
	if r.Header.Get("X-Inertia") != "" {
		return models.FindCounter(r, models.Visits)
	}

	return models.BumpCounter(r, models.Visits)
}
