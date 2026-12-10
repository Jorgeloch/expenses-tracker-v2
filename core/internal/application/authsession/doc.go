// Package authsession issues sessions: a short-lived access token plus a rotating refresh
// token (ADR 0031). It is shared by the use cases that start or renew a session (register,
// login, refresh) and, like tagging and history, belongs to no single module.
package authsession
