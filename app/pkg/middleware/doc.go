// Package middleware holds what every request passes through before its handler, in the router's order: the
// recovery from a panic, the request's identifier and logger, the security headers, the desktop's Host check,
// the rate limit, the body's limit, the session, the user and the forgery check. It also holds the guards a group of routes
// stands behind.
package middleware
