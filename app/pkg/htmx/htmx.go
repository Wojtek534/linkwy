// Package htmx holds what a handler says to htmx beside the answer's body: the event an answer sends to the
// page that asked.
package htmx

import (
	"encoding/json"
	"fmt"

	"github.com/labstack/echo/v4"
)

const (
	// headerRequest is the header htmx sends with each of its requests.
	headerRequest = "HX-Request"
	// headerTrigger is the header in which an answer names the events htmx sends to the page.
	headerTrigger = "HX-Trigger"
)

// IsRequest reports whether htmx sent the request, and so reads the answer's events and swaps its part; any
// other request is a form's or a link's, which is answered with a page or a redirect.
func IsRequest(ctx echo.Context) bool {
	return ctx.Request().Header.Get(headerRequest) == "true"
}

// Trigger makes the answer send the page one event, with the detail its listener reads: a toast to show, a
// list to fetch again. It is called before the answer is written.
func Trigger(ctx echo.Context, event string, detail any) error {
	value, err := json.Marshal(map[string]any{event: detail})
	if err != nil {
		return fmt.Errorf("writing the event %s: %w", event, err)
	}
	ctx.Response().Header().Set(headerTrigger, string(value))
	return nil
}
