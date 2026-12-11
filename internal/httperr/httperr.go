// Package httperr logs failed requests and answers them with a plain error.
package httperr

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

// Log logs why r failed, unless the client disconnected.
func Log(r *http.Request, err error) {
	if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
		return
	}
	// The route pattern stands in for the URL, which can hold feed and login tokens.
	slog.Error("request failed", "method", r.Method, "route", strings.TrimPrefix(r.Pattern, r.Method+" "), "err", err)
}

// Internal logs err and answers 500.
func Internal(w http.ResponseWriter, r *http.Request, err error) {
	Log(r, err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
