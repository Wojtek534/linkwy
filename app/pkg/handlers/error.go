package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/pkg/contextx"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/services"
)

const (
	apiPrefix    = "/api/"
	pageError    = "pages/error"
	messageNoWay = "This address does not take that kind of request."
)

// statuses gives each kind of failure the status it is answered with.
var statuses = map[domain.ErrorCode]int{
	domain.ErrorCodeValidation:     http.StatusBadRequest,
	domain.ErrorCodeAuthentication: http.StatusUnauthorized,
	domain.ErrorCodeAuthorization:  http.StatusForbidden,
	domain.ErrorCodeNotFound:       http.StatusNotFound,
	domain.ErrorCodeRateLimit:      http.StatusTooManyRequests,
	domain.ErrorCodeDatabase:       http.StatusInternalServerError,
	domain.ErrorCodeInternal:       http.StatusInternalServerError,
}

// errorHandler returns the one place a failed request ends in. The log gets the error whole, with its cause; the
// client gets the sentence written for its user, the status and the request's identifier — as a page, as the
// sentence alone where htmx asked, or as JSON under the API's addresses. Nothing of the cause leaves the program.
func errorHandler(c *services.Container) echo.HTTPErrorHandler {
	shown := newLook(c)
	return func(err error, ctx echo.Context) {
		if ctx.Response().Committed {
			return
		}
		appErr := asAppError(err)
		status := statuses[appErr.Code]
		logger := logx.Ctx(ctx).With("status", status, "code", string(appErr.Code), "path", ctx.Request().URL.Path)
		if status >= http.StatusInternalServerError {
			logger.Error("a request failed", logx.Err(err))
		} else {
			logger.Info("a request was refused", logx.Err(err))
		}

		var sendErr error
		switch {
		case ctx.Request().Method == http.MethodHead:
			sendErr = ctx.NoContent(status)
		case strings.HasPrefix(ctx.Request().URL.Path, apiPrefix):
			sendErr = ctx.JSON(status, map[string]any{"error": map[string]string{
				"code":       string(appErr.Code),
				"message":    appErr.Message,
				"request_id": contextx.RequestID(ctx),
			}})
		case status == http.StatusUnauthorized && c.Config.Edition == domain.EditionServer && browserSignIn(ctx):
			sendErr = ctx.Redirect(http.StatusFound, signInPath+"?next="+url.QueryEscape(authReturn(ctx.Request().URL.RequestURI())))
		default:
			p := page.New(ctx)
			p.Name = pageError
			p.Title = http.StatusText(status)
			p.StatusCode = status
			p.Data = map[string]string{"Message": appErr.Message, "Details": appErr.Details}
			p.Look = shown.of(ctx) // a page for nobody, and a look that cannot be read, stay Linkwy's own
			sendErr = c.Renderer.RenderPage(ctx, p)
		}
		if sendErr != nil {
			logger.Error("the error could not be sent", logx.Err(sendErr))
			if !ctx.Response().Committed {
				_ = ctx.NoContent(http.StatusInternalServerError) // nothing more can be said to this client
			}
		}
	}
}

// asAppError returns err as the error a handler should have returned: its own where it is one, the router's
// not-found and wrong-method as theirs, and anything else as an internal error whose cause stays in the log.
func asAppError(err error) *domain.AppError {
	if appErr, ok := errors.AsType[*domain.AppError](err); ok {
		if _, known := statuses[appErr.Code]; known {
			return appErr
		}
		return domain.NewInternalError(err)
	}
	if httpErr, ok := errors.AsType[*echo.HTTPError](err); ok {
		switch httpErr.Code {
		case http.StatusNotFound:
			return domain.NewNotFoundError("page")
		case http.StatusMethodNotAllowed:
			return &domain.AppError{Code: domain.ErrorCodeNotFound, Message: messageNoWay, Err: err}
		case http.StatusUnauthorized:
			return &domain.AppError{Code: domain.ErrorCodeAuthentication, Message: "Please sign in to continue.", Err: err}
		case http.StatusForbidden:
			return &domain.AppError{Code: domain.ErrorCodeAuthorization, Message: "You may not do that.", Err: err}
		case http.StatusTooManyRequests:
			return domain.NewRateLimitError()
		case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType:
			return &domain.AppError{Code: domain.ErrorCodeValidation, Message: "This request could not be read.", Err: err}
		}
	}
	return domain.NewInternalError(err)
}
