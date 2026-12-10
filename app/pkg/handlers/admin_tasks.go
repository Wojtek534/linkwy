package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const tasksPath = "/admin/task"

var taskViews = []struct{ key, label, event string }{
	{"running", "Running", "Started (UTC)"}, {"upcoming", "Upcoming", "Scheduled (UTC)"}, {"succeeded", "Succeeded", "Last execution (UTC)"}, {"failed", "Failed", "Last execution (UTC)"},
}

func taskAddress(ctx echo.Context, state string) string {
	if state == "running" {
		return address(ctx, routenames.AdminTasks)
	}
	return address(ctx, routenames.AdminTaskView, state)
}

func taskDate(value int64) string { return time.UnixMilli(value).UTC().Format("2006-01-02 15:04:05") }

// Tasks renders Backlite's four queue states inside Linkwy's admin frame.
func (h *Admin) Tasks(ctx echo.Context) error {
	state := ctx.Param("view")
	if state == "" {
		state = "running"
	}
	tabs := webcomponents.NewTabs("Task views")
	event := ""
	title := ""
	for _, view := range taskViews {
		tabs.Add(view.label, taskAddress(ctx, view.key))
		if view.key == state {
			event, title = view.event, view.label
		}
	}
	if event == "" {
		return domain.NewNotFoundError("task view")
	}
	page := 1
	if raw := ctx.QueryParam("page"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || n < 1 || n > 1000000 {
			return domain.NewValidationError("Choose a valid page.")
		}
		page = int(n)
	}
	const size = 25
	jobs, err := h.jobs.Jobs(ctx.Request().Context(), state, (page-1)*size, size)
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	path := taskAddress(ctx, state)
	table := webcomponents.NewTable(title + " tasks").AddColumn("Queue").AddColumn("Attempt").AddColumn("Created (UTC)").AddColumn(event).AddActions("Details").WithEmpty(webcomponents.NewEmptyState("No "+strings.ToLower(title)+" tasks", ""))
	for _, job := range jobs[:min(size, len(jobs))] {
		when := "Ready"
		if job.Event.Valid {
			when = taskDate(job.Event.Int64)
		}
		route := routenames.AdminTaskDetail
		if state == "succeeded" || state == "failed" {
			route = routenames.AdminCompletedTask
		}
		table.AddRow(webcomponents.TextCell(job.Queue), webcomponents.TextCell(strconv.Itoa(job.Attempts)), webcomponents.TextCell(taskDate(job.Created)), webcomponents.TextCell(when), webcomponents.LinkCell("View", address(ctx, route, job.ID)))
	}
	view := placeView{Heading: webcomponents.NewHeading("Tasks"), Tabs: tabs.WithCurrent(path), Body: []webcomponents.Part{{Kind: webcomponents.KindTable, Component: table}}}
	if page > 1 {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindLink, Component: webcomponents.NewLink("Previous page", path+"?page="+strconv.Itoa(page-1))})
	}
	if len(jobs) > size {
		view.Body = append(view.Body, webcomponents.Part{Kind: webcomponents.KindLink, Component: webcomponents.NewLink("Next page", path+"?page="+strconv.Itoa(page+1))})
	}
	return h.shell.renderAdmin(ctx, view)
}

// Task uses escaped fields for the record and uses the queue's current state for the return link.
func (h *Admin) Task(ctx echo.Context) error {
	job, err := h.jobs.Job(ctx.Request().Context(), ctx.Param("id"))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NewNotFoundError("task")
	}
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	facts := webcomponents.NewKeyValue().Add("Queue", job.Queue).Add("State", job.State).Add("Attempt", strconv.Itoa(job.Attempts)).Add("Created (UTC)", taskDate(job.Created)).AddMono("Task ID", job.ID)
	for _, v := range taskViews {
		if v.key == job.State && job.Event.Valid {
			facts.Add(v.event, taskDate(job.Event.Int64))
		}
	}
	if job.Failure != "" {
		facts.Add("Recorded failure", job.Failure)
	}
	return h.shell.renderAdmin(ctx, placeView{Heading: webcomponents.NewHeading("Task details").WithTrail(webcomponents.NewTrail().Add("Tasks", taskAddress(ctx, job.State)).Add("Task details", "")), Body: []webcomponents.Part{{Kind: webcomponents.KindKeyValue, Component: facts}}})
}

// Metrics exposes bounded counters without task IDs, payloads or failure messages.
func (h *Admin) Metrics(ctx echo.Context) error {
	counts, err := h.jobs.JobCounts(ctx.Request().Context())
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	var out strings.Builder
	out.WriteString("# HELP linkwy_tasks Tasks by current queue state.\n# TYPE linkwy_tasks gauge\n")
	for _, view := range taskViews {
		fmt.Fprintf(&out, "linkwy_tasks{state=%q} %d\n", view.key, counts[view.key])
	}
	return ctx.Blob(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(out.String()))
}
