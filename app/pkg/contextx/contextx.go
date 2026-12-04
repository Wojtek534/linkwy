// Package contextx names what a request carries from one middleware to the next and to its handler: who sent it,
// its identifier, and the nonce its page's scripts run by.
package contextx

import (
	"github.com/labstack/echo/v4"

	"github.com/wojtek534/linkwy/app/ent"
)

// The keys a request's values stand under.
const (
	keyUser      = "linkwy.user"
	keyAccessKey = "linkwy.api_key"
	keyRequestID = "linkwy.request_id"
	keyNonce     = "linkwy.nonce"
	keyIconPack  = "linkwy.icon_pack"
)

// SetUser records who the request comes from.
func SetUser(ctx echo.Context, user *ent.User) {
	ctx.Set(keyUser, user)
}

// User returns who the request comes from, or nil where nobody is signed in.
func User(ctx echo.Context) *ent.User {
	user, _ := ctx.Get(keyUser).(*ent.User)
	return user
}

// SetAPIKey records the API key the request was sent with.
func SetAPIKey(ctx echo.Context, key *ent.APIKey) {
	ctx.Set(keyAccessKey, key)
}

// APIKey returns the API key the request was sent with, or nil where it came with none.
func APIKey(ctx echo.Context) *ent.APIKey {
	key, _ := ctx.Get(keyAccessKey).(*ent.APIKey)
	return key
}

// SetRequestID records the request's identifier, which its log lines and its error page share.
func SetRequestID(ctx echo.Context, id string) {
	ctx.Set(keyRequestID, id)
}

// RequestID returns the request's identifier, or an empty string before one is given.
func RequestID(ctx echo.Context) string {
	id, _ := ctx.Get(keyRequestID).(string)
	return id
}

// SetNonce records the nonce the response's content security policy names.
func SetNonce(ctx echo.Context, nonce string) {
	ctx.Set(keyNonce, nonce)
}

// Nonce returns the nonce a script element of the page must carry to run.
func Nonce(ctx echo.Context) string {
	nonce, _ := ctx.Get(keyNonce).(string)
	return nonce
}

// CSRFKey is where the forgery check leaves a request's token.
const CSRFKey = "linkwy.csrf"

// CSRFToken returns the request's forgery token, which every form of its page sends back; it is empty where
// the request passed no forgery check.
func CSRFToken(ctx echo.Context) string {
	token, _ := ctx.Get(CSRFKey).(string)
	return token
}

// SetIconPack records the name of the icon pack the request's user draws the interface with, once it was
// read, so that a request reads it once.
func SetIconPack(ctx echo.Context, pack string) {
	ctx.Set(keyIconPack, pack)
}

// IconPack returns the name of the request's user's icon pack, and whether it was read yet.
func IconPack(ctx echo.Context) (string, bool) {
	pack, ok := ctx.Get(keyIconPack).(string)
	return pack, ok
}
