package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

// Workspace serves a workspace's board. It answers as its frame alone until its package fills it.
type Workspace struct {
	shell *shell
}

func init() {
	Register(new(Workspace))
}

// Init takes what the handler needs from the container.
func (h *Workspace) Init(c *services.Container) error {
	h.shell = newShell(c)
	return nil
}

// Routes returns the handler's rows of the route table.
func (h *Workspace) Routes() []Route {
	return []Route{
		{Method: http.MethodGet, Path: "/workspace/:" + paramUUID, Name: routenames.Workspace, Guard: GuardUser, Handler: h.Board},
	}
}

// Board renders one workspace's board: 404 where the user has no such workspace.
func (h *Workspace) Board(ctx echo.Context) error {
	id, err := objectUUID(ctx, "workspace")
	if err != nil {
		return err
	}
	lib, err := h.shell.load(ctx)
	if err != nil {
		return err
	}
	var workspace *ent.Workspace
	for _, listed := range lib.workspaces {
		if listed.UUID == id {
			workspace = listed
		}
	}
	if workspace == nil {
		return domain.NewNotFoundError("workspace")
	}
	heading := webcomponents.NewHeading(named(workspace.Name, untitledWorkspace)).WithIcon(iconWorkspace, string(workspace.Color))
	return h.shell.render(ctx, lib, newEmptyPlace(heading,
		"No workpods on this board yet", "Workpods you add to this workspace show here, a card each."))
}
