package handlers

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"kosyrevsasha/gokeeper/server/middlewarex"
	"kosyrevsasha/gokeeper/server/services"
)

type updateReq struct {
	EncBlob  *string `json:"enc_blob,omitempty"`
	MetaData *string `json:"meta_data,omitempty"`
}

type itemDTO struct {
	ID        string `json:"id"`
	EncBlob   string `json:"enc_blob"`
	MetaData  string `json:"meta_data,omitempty"`
	CreatedAt string `json:"created_at"`
}

// CreateItem creates a new encrypted item for the authenticated user.
// The request must include a base64-encoded enc_blob and optional meta_data.
func CreateItem(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middlewarex.CtxUserID)
		userID, ok := val.(uuid.UUID)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		var req struct {
			EncBlob  string `json:"enc_blob"`
			MetaData string `json:"meta_data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		raw, err := base64.StdEncoding.DecodeString(req.EncBlob)
		if err != nil || len(raw) == 0 {
			http.Error(w, "invalid enc_blob", http.StatusBadRequest)
			return
		}

		id, err := services.CreateItem(r.Context(), db, userID, raw, req.MetaData)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": id.String()})
	}
}

// ListItems returns a paginated list of the user's items. It supports
// optional substring filtering via meta_contains and limit/offset.
func ListItems(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middlewarex.CtxUserID)
		userID, ok := val.(uuid.UUID)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		q := r.URL.Query()
		filter := strings.TrimSpace(q.Get("meta_contains"))

		reqLimit, _ := strconv.Atoi(q.Get("limit"))
		reqOffset, _ := strconv.Atoi(q.Get("offset"))
		limit, offset := normLimitOffset(reqLimit, reqOffset)

		items, total, err := services.ListItemsWithFilter(r.Context(), db, userID, filter, limit, offset)
		if err != nil {
			http.Error(w, "failed to list", http.StatusInternalServerError)
			return
		}

		type itemDTO struct {
			ID        string `json:"id"`
			EncBlob   string `json:"enc_blob"`
			MetaData  string `json:"meta_data"`
			CreatedAt string `json:"created_at"`
		}
		resp := struct {
			Items  []itemDTO `json:"items"`
			Total  int64     `json:"total"`
			Limit  int       `json:"limit"`
			Offset int       `json:"offset"`
			Filter string    `json:"filter"`
		}{
			Items:  make([]itemDTO, 0, len(items)),
			Total:  total,
			Limit:  limit,
			Offset: offset,
			Filter: filter,
		}
		for _, it := range items {
			meta := ""
			if it.MetaData.Valid {
				meta = it.MetaData.String
			}
			resp.Items = append(resp.Items, itemDTO{
				ID:        it.ID.String(),
				EncBlob:   base64.StdEncoding.EncodeToString(it.EncBlob),
				MetaData:  meta,
				CreatedAt: it.CreatedAt.UTC().Format(time.RFC3339),
			})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

// GetItem returns a single item by ID for the authenticated user.
func GetItem(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middlewarex.CtxUserID)
		userID, ok := val.(uuid.UUID)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}

		it, err := services.GetItem(r.Context(), db, userID, id)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		meta := ""
		if it.MetaData.Valid {
			meta = it.MetaData.String
		}

		resp := itemDTO{
			ID:        it.ID.String(),
			EncBlob:   base64.StdEncoding.EncodeToString(it.EncBlob),
			MetaData:  meta,
			CreatedAt: it.CreatedAt.UTC().Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

// DeleteItem removes the item by ID for the authenticated user.
func DeleteItem(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middlewarex.CtxUserID)
		userID, ok := val.(uuid.UUID)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}

		n, err := services.DeleteItem(r.Context(), db, userID, id)
		if err != nil {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		if n == 0 {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// UpdateItem updates the item's encrypted blob and/or meta_data. Fields are
// optional; if omitted, they are not modified.
func UpdateItem(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middlewarex.CtxUserID)
		userID, ok := val.(uuid.UUID)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			http.Error(w, "bad id", http.StatusBadRequest)
			return
		}

		var req updateReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		var metaPtr *sql.NullString
		if req.MetaData != nil {
			ns := sql.NullString{String: *req.MetaData, Valid: true}
			metaPtr = &ns
		}

		n, err := services.UpdateItem(r.Context(), db, userID, id, req.EncBlob, metaPtr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if n == 0 {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func normLimitOffset(lim, off int) (int, int) {
	if lim <= 0 || lim > 500 {
		lim = 100
	}
	if off < 0 {
		off = 0
	}
	return lim, off
}
