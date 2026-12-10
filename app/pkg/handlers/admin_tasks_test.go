package handlers

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wojtek534/linkwy/app/ent/session"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/tasks"
	"github.com/wojtek534/linkwy/app/pkg/tests"
)

func TestAdminTasks_LiveQueueDetailAndMetrics(t *testing.T) {
	router, c, _ := newRouter(t, domain.EditionServer)
	ctx := t.Context()
	admin := enrolledAdmin(t, c)
	cookie := signIn(t, c, admin)
	get := func(path string, cookie *http.Cookie) *tests.Response {
		r := tests.NewRequest(t, router, path).Host(serverHost)
		if cookie != nil {
			r.Cookie(cookie)
		}
		return r.Do()
	}
	require.Equal(t, 404, get("/metrics", cookie).Code)
	c.Config.Metrics.Enabled = true
	var err error
	router, err = NewRouter(c)
	require.NoError(t, err)
	ids, err := c.Tasks.Client.Add(tasks.RulesApply{UserID: admin.ID}).Save()
	require.NoError(t, err)
	require.Len(t, ids, 1)
	up := get(tasksPath+"/upcoming", cookie)
	require.Equal(t, 200, up.Code)
	require.Contains(t, up.Document().Find("main table").Text(), "rules.apply")
	p := tasksPath + "/task/" + ids[0]
	require.Contains(t, get(p, cookie).Document().Find("main").Text(), "upcoming")
	now := time.Now().UTC().UnixMilli()
	_, err = c.Database.DB.ExecContext(ctx, "UPDATE backlite_tasks SET claimed_at=?,attempts=1 WHERE id=?", now, ids[0])
	require.NoError(t, err)
	require.Contains(t, get(tasksPath, cookie).Document().Find("main table").Text(), "rules.apply")
	for _, status := range []int{0, 1} {
		id := "ok"
		if status == 0 {
			id = "bad"
		}
		_, err = c.Database.DB.ExecContext(ctx, "INSERT INTO backlite_tasks_completed(id,created_at,queue,last_executed_at,attempts,succeeded,task,error) VALUES(?,?,?,?,1,?,?,?)", id, now, "test.queue", now, status, []byte("private-payload"), "<em>fixture failure</em>")
		require.NoError(t, err)
	}
	for _, view := range []string{"succeeded", "failed"} {
		require.Contains(t, get(tasksPath+"/"+view, cookie).Document().Find("main table").Text(), "test.queue")
	}
	detail := get(tasksPath+"/completed/bad", cookie)
	require.Contains(t, detail.Body.String(), "&lt;em&gt;fixture failure&lt;/em&gt;")
	require.NotContains(t, detail.Body.String(), "private-payload")
	require.Equal(t, 404, get(tasksPath+"/task/missing", cookie).Code)
	require.Equal(t, 400, get(tasksPath+"/running?page=-1", cookie).Code)
	metrics := get("/metrics", cookie)
	require.Equal(t, 200, metrics.Code)
	for _, state := range []string{"running", "succeeded", "failed"} {
		require.Contains(t, metrics.Body.String(), `state="`+state+`"} 1`)
	}
	require.NotContains(t, metrics.Body.String(), "fixture")
	member := signIn(t, c, c.ORM.User.Create().SetEmail("member@example.org").SaveX(ctx))
	for _, path := range []string{tasksPath, tasksPath + "/running", tasksPath + "/upcoming", tasksPath + "/failed", tasksPath + "/succeeded", p, tasksPath + "/completed/bad", "/metrics"} {
		require.Equal(t, 401, get(path, nil).Code)
		require.Equal(t, 403, get(path, member).Code)
	}
	c.ORM.Session.Update().Where(session.UserID(admin.ID)).SetLastSignInAt(time.Now().Add(-16 * time.Minute)).ExecX(ctx)
	require.Equal(t, 401, get(p, cookie).Code)
	require.Equal(t, 401, get("/metrics", cookie).Code)
	desktop, _, _ := newRouter(t, domain.EditionDesktop)
	require.Contains(t, strings.TrimSpace(tests.NewRequest(t, desktop, tasksPath+"/upcoming").Do().Document().Find("main").Text()), "No upcoming tasks")
}
