package httperr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInternal(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	canceled := fmt.Errorf("get feed user: %w", context.Canceled)
	for _, tc := range []struct {
		name         string
		err          error
		disconnected bool
		want         string
	}{
		{"failure", errors.New("boom"), false, `method=GET route=/feed/{token} err=boom`},
		{"failure after disconnect", errors.New("boom"), true, "err=boom"},
		{"client disconnected", canceled, true, ""},
		{"canceled for another reason", canceled, false, "context canceled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logs.Reset()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.disconnected {
				cancel()
			}
			mux := http.NewServeMux()
			mux.HandleFunc("GET /feed/{token}", func(w http.ResponseWriter, r *http.Request) { Internal(w, r, tc.err) })
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, httptest.NewRequestWithContext(ctx, http.MethodGet, "/feed/s3cret", nil))
			if res.Code != http.StatusInternalServerError || res.Body.String() != "internal error\n" {
				t.Errorf("got %d %q", res.Code, res.Body)
			}
			got := logs.String()
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) || strings.Contains(got, "s3cret") {
				t.Errorf("log = %q, want %q", got, tc.want)
			}
		})
	}
}
