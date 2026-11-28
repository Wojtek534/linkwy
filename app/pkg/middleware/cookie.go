package middleware

import (
	"net/http"

	"github.com/wojtek534/linkwy/app/pkg/domain"
)

const (
	// cookieHostPrefix binds a cookie to the one host that set it, over HTTPS and for every path.
	cookieHostPrefix = "__Host-"
	cookieSameSite   = http.SameSiteLaxMode
)

// cookieName returns a cookie's name for the edition. A server's carries the __Host- prefix; the desktop's
// cannot, since the prefix asks for a Secure cookie and the desktop answers on plain loopback.
func cookieName(edition domain.Edition, name string) string {
	if edition == domain.EditionServer {
		return cookieHostPrefix + name
	}
	return name
}
