package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"hyper/internal/auth"
	"hyper/internal/calendar"
	"hyper/internal/db"
	"hyper/internal/httperr"
)

// Page is one slice of a list endpoint; Total counts the whole list and is 0 when Offset is past its end.
type Page[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
}

const (
	defaultLimit = 50
	maxLimit     = 200
)

// page reads ?offset= and ?limit= (default 50, at most 200).
func page(w http.ResponseWriter, r *http.Request) (offset, limit int64, ok bool) {
	q := r.URL.Query()
	offset, limit = 0, defaultLimit
	var err error
	if s := q.Get("offset"); s != "" {
		if offset, err = strconv.ParseInt(s, 10, 64); err != nil || offset < 0 {
			http.Error(w, "offset must be a whole number of at least 0", http.StatusBadRequest)
			return 0, 0, false
		}
	}
	if s := q.Get("limit"); s != "" {
		if limit, err = strconv.ParseInt(s, 10, 64); err != nil || limit < 1 || limit > maxLimit {
			http.Error(w, "limit must be a whole number from 1 to 200", http.StatusBadRequest)
			return 0, 0, false
		}
	}
	return offset, limit, true
}

// pageTotal reads COUNT(*) OVER () from the first row; past the end there is none, so it reruns the query from the start for one row.
func pageTotal[R any](rows []R, off int64, total func(R) int64, first func() ([]R, error)) (int64, error) {
	if len(rows) == 0 && off > 0 {
		var err error
		if rows, err = first(); err != nil {
			return 0, err
		}
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return total(rows[0]), nil
}

// Collection is one of the user's Collections.
type Collection struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type collectionBody struct {
	Name string `json:"name"`
}

const maxCollectionName = 100

// collectionName decodes the body and returns the trimmed name, or writes 400.
func collectionName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var b collectionBody
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return "", false
	}
	name := strings.TrimSpace(b.Name)
	if name == "" || len([]rune(name)) > maxCollectionName {
		http.Error(w, "name must be 1 to 100 characters", http.StatusBadRequest)
		return "", false
	}
	return name, true
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		http.NotFound(w, r)
	}
	return id, err == nil
}

// ownCollection returns the {cid} Collection if it belongs to the user, else writes 404.
func (a API) ownCollection(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, ok := pathID(w, r, "cid")
	if !ok {
		return 0, false
	}
	_, err := a.Q.GetCollection(r.Context(), db.GetCollectionParams{ID: id, UserID: auth.User(r.Context()).ID})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "collection not found", http.StatusNotFound)
		return 0, false
	}
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("get collection %d: %w", id, err))
		return 0, false
	}
	return id, true
}

func (a API) listCollections(w http.ResponseWriter, r *http.Request) {
	off, lim, ok := page(w, r)
	if !ok {
		return
	}
	p := db.ListCollectionsParams{UserID: auth.User(r.Context()).ID, Off: off, Lim: lim}
	rows, err := a.Q.ListCollections(r.Context(), p)
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("list collections: %w", err))
		return
	}
	out := Page[Collection]{Items: make([]Collection, 0, len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, Collection{row.ID, row.Name})
	}
	p.Off, p.Lim = 0, 1
	out.Total, err = pageTotal(rows, off, func(r db.ListCollectionsRow) int64 { return r.Total },
		func() ([]db.ListCollectionsRow, error) { return a.Q.ListCollections(r.Context(), p) })
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("count collections: %w", err))
		return
	}
	writeJSON(w, out)
}

func (a API) createCollection(w http.ResponseWriter, r *http.Request) {
	name, ok := collectionName(w, r)
	if !ok {
		return
	}
	row, err := a.Q.CreateCollection(r.Context(), db.CreateCollectionParams{UserID: auth.User(r.Context()).ID, Name: name})
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("create collection: %w", err))
		return
	}
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, Collection{row.ID, row.Name})
}

func (a API) renameCollection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "cid")
	if !ok {
		return
	}
	name, ok := collectionName(w, r)
	if !ok {
		return
	}
	row, err := a.Q.RenameCollection(r.Context(), db.RenameCollectionParams{Name: name, ID: id, UserID: auth.User(r.Context()).ID})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "collection not found", http.StatusNotFound)
		return
	}
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("rename collection %d: %w", id, err))
		return
	}
	writeJSON(w, Collection{row.ID, row.Name})
}

func (a API) deleteCollection(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "cid")
	if !ok {
		return
	}
	n, err := a.Q.DeleteCollection(r.Context(), db.DeleteCollectionParams{ID: id, UserID: auth.User(r.Context()).ID})
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("delete collection %d: %w", id, err))
		return
	}
	if n == 0 {
		http.Error(w, "collection not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// addToCollection tracks the Item first, so a Collection never holds an untracked Item.
func (a API) addToCollection(w http.ResponseWriter, r *http.Request) {
	cid, ok := a.ownCollection(w, r)
	if !ok {
		return
	}
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	if err := a.trackItem(r.Context(), id); err != nil {
		catalogError(w, r, err)
		return
	}
	if err := a.Q.AddCollectionItem(r.Context(), db.AddCollectionItemParams{CollectionID: cid, UserID: auth.User(r.Context()).ID, ItemID: id}); err != nil {
		httperr.Internal(w, r, fmt.Errorf("add item %d to collection %d: %w", id, cid, err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a API) removeFromCollection(w http.ResponseWriter, r *http.Request) {
	cid, ok := a.ownCollection(w, r)
	if !ok {
		return
	}
	id, ok := itemID(w, r)
	if !ok {
		return
	}
	if err := a.Q.RemoveCollectionItem(r.Context(), db.RemoveCollectionItemParams{CollectionID: cid, UserID: auth.User(r.Context()).ID, ItemID: id}); err != nil {
		httperr.Internal(w, r, fmt.Errorf("remove item %d from collection %d: %w", id, cid, err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a API) library(w http.ResponseWriter, r *http.Request) {
	a.listItems(w, r, 0)
}

func (a API) collectionItems(w http.ResponseWriter, r *http.Request) {
	if cid, ok := a.ownCollection(w, r); ok {
		a.listItems(w, r, cid)
	}
}

// listItems serves a Library or Collection page; ?list=upcoming|released, ?type=movie|series|game, ?platform= and ?genre= narrow it, otherwise newest tracked first.
func (a API) listItems(w http.ResponseWriter, r *http.Request, collectionID int64) {
	list := r.URL.Query().Get("list")
	if list != "" && list != "upcoming" && list != "released" {
		http.Error(w, "list must be upcoming or released", http.StatusBadRequest)
		return
	}
	mediaType := r.URL.Query().Get("type")
	if !calendar.ValidMediaType(mediaType) {
		http.Error(w, "type must be movie, series or game", http.StatusBadRequest)
		return
	}
	off, lim, ok := page(w, r)
	if !ok {
		return
	}
	v, err := a.view(r.Context())
	if err != nil {
		httperr.Internal(w, r, err)
		return
	}
	p := db.ListLibraryPageParams{
		Region: v.region, CollectionID: collectionID, Lang: v.lang, InstanceLang: v.instanceLang, UserID: v.userID,
		Today: a.Calendar.Today(auth.User(r.Context())), List: list, MediaType: mediaType, Platforms: names(r, "platform"), Genres: names(r, "genre"), Off: off, Lim: lim,
	}
	rows, err := a.Q.ListLibraryPage(r.Context(), p)
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("list library page: %w", err))
		return
	}
	out := Page[ItemSummary]{Items: make([]ItemSummary, 0, len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, a.withImage(r.Context(), ItemSummary{row.ID, row.MediaType, row.Name, row.Cover, row.PrimaryDate, row.PrimaryPrecision, true, "", row.Removed}))
	}
	p.Off, p.Lim = 0, 1
	out.Total, err = pageTotal(rows, off, func(r db.ListLibraryPageRow) int64 { return r.Total },
		func() ([]db.ListLibraryPageRow, error) { return a.Q.ListLibraryPage(r.Context(), p) })
	if err != nil {
		httperr.Internal(w, r, fmt.Errorf("count library items: %w", err))
		return
	}
	writeJSON(w, out)
}
