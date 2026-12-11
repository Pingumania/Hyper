package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"hyper/internal/db"
	"hyper/internal/httperr"
)

// User is one account as admins see it in GET /api/users.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Disabled bool   `json:"disabled"`
}

func (a API) listUsers(w http.ResponseWriter, r *http.Request) {
	off, lim, ok := page(w, r)
	if !ok {
		return
	}
	p := db.ListUsersParams{Off: off, Lim: lim}
	rows, err := a.Q.ListUsers(r.Context(), p)
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("list users: %w", err))
		return
	}
	out := Page[User]{Items: make([]User, 0, len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, User{row.ID, row.Username, row.Role, row.Disabled != 0})
	}
	p.Off, p.Lim = 0, 1
	out.Total, err = pageTotal(rows, off, func(r db.ListUsersRow) int64 { return r.Total },
		func() ([]db.ListUsersRow, error) { return a.Q.ListUsers(r.Context(), p) })
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("count users: %w", err))
		return
	}
	writeJSON(w, out)
}

// patchUser takes {"role": "admin"|"user", "disabled": bool}; omitted fields stay unchanged.
func (a API) patchUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "uid")
	if !ok {
		return
	}
	var req struct {
		Role     *string `json:"role"`
		Disabled *bool   `json:"disabled"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, `body must be {"role"?: "admin"|"user", "disabled"?: bool}`, http.StatusBadRequest)
		return
	}
	if req.Role != nil && *req.Role != "admin" && *req.Role != "user" {
		http.Error(w, `role must be "admin" or "user"`, http.StatusBadRequest)
		return
	}
	u, err := a.Q.GetUser(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("get user %d: %w", id, err))
		return
	}
	p := db.UpdateUserAccessParams{ID: id, Role: u.Role, Disabled: u.Disabled}
	if req.Role != nil {
		p.Role = *req.Role
	}
	if req.Disabled != nil {
		p.Disabled = 0
		if *req.Disabled {
			p.Disabled = 1
		}
	}
	u, err = a.Q.UpdateUserAccess(r.Context(), p)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, errLastAdmin, http.StatusConflict)
		return
	}
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("update user %d: %w", id, err))
		return
	}
	if u.Disabled != 0 {
		if err := a.Q.DeleteUserSessions(r.Context(), id); err != nil {
			httperr.Internal(w, r, fmt.Errorf("delete sessions of user %d: %w", id, err))
			return
		}
	}
	writeJSON(w, User{u.ID, u.Username, u.Role, u.Disabled != 0})
}

const errLastAdmin = "the instance needs at least one enabled admin"

func (a API) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "uid")
	if !ok {
		return
	}
	n, err := a.Q.DeleteUser(r.Context(), id)
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("delete user %d: %w", id, err))
		return
	}
	if n == 0 {
		if _, err := a.Q.GetUser(r.Context(), id); errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
		} else if err != nil {
			httperr.Internal(w, r, fmt.Errorf("get user %d: %w", id, err))
		} else {
			http.Error(w, errLastAdmin, http.StatusConflict)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
