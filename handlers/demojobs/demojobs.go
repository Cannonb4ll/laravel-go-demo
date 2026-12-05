package demojobs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
)

func Store(r *web.Request) *web.Response {
	if _, err := queue.Dispatch(r, jobs.ProcessDemoJob{}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Job queued. A queue worker will pick it up.")

	return web.Redirect("/")
}
