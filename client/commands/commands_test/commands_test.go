package commands_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"kosyrevsasha/gokeeper/client/localcfg"
)

// memItem - item in memory
type memItem struct {
	ID        string
	EncBlob   string
	Meta      string
	CreatedAt time.Time
}

// fakeServer - server for tests
type fakeServer struct {
	t             *testing.T
	srv           *httptest.Server
	items         map[string]memItem
	nextID        int
	accessOK      string
	refreshOK     string
	userID        string
	failFirstList bool
}

// newFakeServer - fakeServer builder
func newFakeServer(t *testing.T) *fakeServer {
	fs := &fakeServer{
		t:             t,
		items:         map[string]memItem{},
		nextID:        1,
		accessOK:      "access-1",
		refreshOK:     "refresh-1",
		userID:        "11111111-1111-1111-1111-111111111111",
		failFirstList: true,
	}
	mux := http.NewServeMux()

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, `{"ok":true}`)
	})

	// login
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]string
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req["email"] == "" || req["password"] == "" {
			http.Error(w, "bad creds", 400)
			return
		}
		resp := map[string]any{
			"access_token":  fs.accessOK,
			"refresh_token": fs.refreshOK,
			"expires_in":    900,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	// me
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		if !fs.authOK(r) {
			http.Error(w, "unauthorized", 401)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"user_id": fs.userID})
	})

	// refresh
	mux.HandleFunc("/token/refresh", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		if req.RefreshToken != fs.refreshOK {
			http.Error(w, "bad refresh", 400)
			return
		}
		fs.accessOK = "access-2"
		fs.refreshOK = "refresh-2"
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  fs.accessOK,
			"refresh_token": fs.refreshOK,
			"expires_in":    900,
		})
	})

	// POST /items
	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			if !fs.authOK(r) {
				http.Error(w, "unauthorized", 401)
				return
			}

			var req map[string]any
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad json", 400)
				return
			}
			enc, _ := req["enc_blob"].(string)
			meta, _ := req["meta_data"].(string)
			if strings.TrimSpace(enc) == "" {
				http.Error(w, "empty enc_blob", 400)
				return
			}

			id := fs.next()
			fs.items[id] = memItem{ID: id, EncBlob: enc, Meta: meta, CreatedAt: time.Now()}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
		case http.MethodGet:
			// for first GET return 401, just check autorefresh
			if fs.failFirstList {
				fs.failFirstList = false
				http.Error(w, "unauthorized", 401)
				return
			}
			if !fs.authOK(r) {
				http.Error(w, "unauthorized", 401)
				return
			}
			type dto struct {
				ID, EncBlob, MetaData, CreatedAt string
			}
			resp := struct {
				Items  []dto  `json:"items"`
				Total  int64  `json:"total"`
				Limit  int    `json:"limit"`
				Offset int    `json:"offset"`
				Filter string `json:"filter"`
			}{Limit: 100, Offset: 0}
			for _, it := range fs.items {
				resp.Items = append(resp.Items, dto{
					ID: it.ID, EncBlob: it.EncBlob, MetaData: it.Meta, CreatedAt: it.CreatedAt.UTC().Format(time.RFC3339),
				})
				resp.Total++
			}
			_ = json.NewEncoder(w).Encode(resp)
		default:
			http.NotFound(w, r)
		}
	})

	// /items/{id}
	mux.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		if !fs.authOK(r) {
			http.Error(w, "unauthorized", 401)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/items/")
		it, ok := fs.items[id]
		if !ok {
			http.NotFound(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":         it.ID,
				"enc_blob":   it.EncBlob,
				"meta_data":  it.Meta,
				"created_at": it.CreatedAt.UTC().Format(time.RFC3339),
			})
		case http.MethodPut:
			var req map[string]any
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad json", 400)
				return
			}
			if v, ok := req["enc_blob"].(string); ok {
				it.EncBlob = v
			}
			if v, ok := req["meta_data"].(string); ok {
				it.Meta = v
			}
			fs.items[id] = it
			w.WriteHeader(http.StatusNoContent)
		case http.MethodDelete:
			delete(fs.items, id)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	})

	fs.srv = httptest.NewServer(mux)
	return fs
}

// authOK - successfull auth
func (fs *fakeServer) authOK(r *http.Request) bool {
	return r.Header.Get("Authorization") == "Bearer "+fs.accessOK
}

// next - returns new ID as string
func (fs *fakeServer) next() string {
	fs.nextID++
	return strconv.Itoa(fs.nextID)
}

// setupClientEnv - preparing temporary config directory and stdin with password
func setupClientEnv(t *testing.T, serverURL string, cfgOpt func(*localcfg.Config)) func() {
	t.Helper()
	tmp := t.TempDir()
	os.Setenv("XDG_CONFIG_HOME", tmp) // for linux

	cfg, _ := localcfg.Load()
	cfg.ServerURL = serverURL
	cfg.AccessToken = "access-1"
	cfg.RefreshToken = "refresh-1"
	cfg.UserID = "11111111-1111-1111-1111-111111111111"
	if cfgOpt != nil {
		cfgOpt(cfg)
	}
	_ = localcfg.Save(cfg)

	// stdin: password "secret\n"
	pr, pw, _ := os.Pipe()
	_, _ = pw.Write([]byte("secret\n"))
	_ = pw.Close()
	oldStdin := os.Stdin
	os.Stdin = pr

	return func() {
		os.Stdin = oldStdin
	}
}
