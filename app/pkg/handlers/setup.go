package handlers

import (
	"errors"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/config"
	"github.com/wojtek534/linkwy/app/pkg/domain"
	"github.com/wojtek534/linkwy/app/pkg/logx"
	"github.com/wojtek534/linkwy/app/pkg/page"
	"github.com/wojtek534/linkwy/app/pkg/routenames"
	"github.com/wojtek534/linkwy/app/pkg/services"
	"github.com/wojtek534/linkwy/app/pkg/webcomponents"
)

const setupTitle = "Create the first admin"

// localSetup permits the host installation step only on a loopback listener, from a
// loopback peer and authority, before the operator enables their reverse proxy.
func localSetup(c config.Config, req *http.Request) bool {
	peer, err := netip.ParseAddrPort(req.RemoteAddr)
	if err != nil || !peer.Addr().Unmap().IsLoopback() || !loopbackName(c.HTTP.Host) {
		return false
	}
	host, port, err := net.SplitHostPort(req.Host)
	if err != nil {
		if c.Port() != 80 {
			return false
		}
		host, port = strings.Trim(req.Host, "[]"), "80"
	}
	if !loopbackName(host) || port != strconv.Itoa(c.Port()) {
		return false
	}
	for key := range req.Header {
		key = strings.ToLower(key)
		if key == "forwarded" || key == "x-real-ip" || strings.HasPrefix(key, "x-forwarded-") {
			return false
		}
	}
	return true
}

func loopbackName(host string) bool {
	ip, err := netip.ParseAddr(host)
	return strings.EqualFold(host, "localhost") || (err == nil && ip.Unmap().IsLoopback())
}

// Setup serves the local installation form, available only before any server account exists.
type Setup struct {
	config   config.Config
	accounts *services.OperatorAccounts
	renderer *services.Renderer
}

func init() { Register(new(Setup)) }

// Init binds the form to this installation.
func (h *Setup) Init(c *services.Container) error {
	h.config, h.renderer, h.accounts = c.Config, c.Renderer, services.NewOperatorAccounts(c.Database.DB)
	return nil
}

// Routes registers only server routes. Both use the normal forgery checks.
func (h *Setup) Routes() []Route {
	if h.config.Edition != domain.EditionServer {
		return nil
	}
	return []Route{
		{Method: http.MethodGet, Path: "/setup", Name: routenames.Setup, Guard: GuardPublic, Handler: h.Install},
		{Method: http.MethodPost, Path: "/setup", Name: routenames.SetupCreate, Guard: GuardPublic, Handler: h.Install},
	}
}

type firstAdminForm struct {
	Name     string `form:"name" label:"Name" validate:"required" autocomplete:"name"`
	Email    string `form:"email" label:"Email" kind:"email" validate:"required" autocomplete:"username"`
	Password string `form:"password" label:"New password" kind:"password" validate:"required" autocomplete:"new-password" help:"Use at least 15 characters. Spaces are welcome."`
}

// Install accepts passwords from the form body alone. No password is passed to the renderer.
func (h *Setup) Install(ctx echo.Context) error {
	req := ctx.Request()
	if !localSetup(h.config, req) {
		return domain.NewNotFoundError("page")
	}
	open, err := h.accounts.SetupOpen(req.Context())
	if err != nil {
		return domain.NewDatabaseError(err)
	}
	if !open {
		return domain.NewNotFoundError("page")
	}
	p := page.New(ctx)
	p.Name, p.Title = "pages/setup", setupTitle
	var values firstAdminForm
	var failed map[string]string
	if req.Method == http.MethodPost {
		media, _, err := mime.ParseMediaType(req.Header.Get(echo.HeaderContentType))
		if err != nil || media != echo.MIMEApplicationForm || req.ParseForm() != nil {
			return domain.NewValidationError("Submit the installation form again.")
		}
		values.Name, values.Email = req.PostForm.Get("name"), req.PostForm.Get("email")
		id, err := h.accounts.CreateFirst(req.Context(), values.Name, values.Email, req.PostForm.Get("password"))
		switch {
		case err == nil:
			logx.Ctx(ctx).Info("first administrator created", "user", id, "remote_ip", ctx.RealIP())
			p.StatusCode, p.Title = http.StatusCreated, "Administrator created"
			return h.renderer.RenderPage(ctx, p)
		case errors.Is(err, services.ErrSetupClosed):
			return domain.NewNotFoundError("page")
		default:
			field, ok := errors.AsType[*services.CredentialFieldError](err)
			if !ok {
				return domain.NewInternalError(err)
			}
			failed = map[string]string{field.Field: field.Message}
			p.StatusCode = http.StatusUnprocessableEntity
		}
	}
	p.Data, err = webcomponents.NewForm(address(ctx, routenames.SetupCreate), p.CSRF, "Create admin").From(values, failed, nil)
	if err != nil {
		return domain.NewInternalError(err)
	}
	return h.renderer.RenderPage(ctx, p)
}
