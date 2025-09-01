package main_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"kosyrevsasha/gokeeper/server/router"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kosyrevsasha/gokeeper/server/config"
)

func mustDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("PG_DSN_TEST")
	if dsn == "" {
		t.Skip("PG_DSN_TEST not set; skipping server handler tests")
	}
	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func resetDB(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	_, _ = db.Exec(ctx, `DELETE FROM vault_items`)
	_, _ = db.Exec(ctx, `DELETE FROM sessions`)
	_, _ = db.Exec(ctx, `DELETE FROM users`)
}

func srv(t *testing.T, db *pgxpool.Pool) (*httptest.Server, *http.Client) {
	t.Helper()
	authCfg := config.Auth{
		JWTSecret:  []byte("test-secret"),
		AccessTTL:  3 * time.Minute,
		RefreshTTL: 24 * time.Hour,
	}
	ts := httptest.NewServer(router.NewRouter(db, authCfg))
	t.Cleanup(ts.Close)
	return ts, ts.Client()
}

func postJSON(t *testing.T, c *http.Client, url string, body any, auth string) (*http.Response, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		bs, _ := json.Marshal(body)
		r = bytes.NewReader(bs)
	}
	req, _ := http.NewRequest(http.MethodPost, url, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, b
}

func getJSON(t *testing.T, c *http.Client, url string, auth string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, b
}

func putJSON(t *testing.T, c *http.Client, url string, body any, auth string) (*http.Response, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		bs, _ := json.Marshal(body)
		r = bytes.NewReader(bs)
	}
	req, _ := http.NewRequest(http.MethodPut, url, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("PUT %s: %v", url, err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, b
}

func delReq(t *testing.T, c *http.Client, url string, auth string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodDelete, url, nil)
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("DELETE %s: %v", url, err)
	}
	return resp
}

func TestHandlers_AuthGuards_AndValidation(t *testing.T) {
	db := mustDB(t)
	resetDB(t, db)
	ts, httpc := srv(t, db)

	// /items без токена -> 401
	{
		resp, _ := getJSON(t, httpc, ts.URL+"/items", "")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("items without token: want 401, got %d", resp.StatusCode)
		}
	}

	// register/login чтобы получить токен
	var access string
	{
		resp, body := postJSON(t, httpc, ts.URL+"/register",
			map[string]string{"email": "alice@example.com", "password": "S3cret!!"}, "")
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
			t.Fatalf("register: %d %s", resp.StatusCode, string(body))
		}
		resp, body = postJSON(t, httpc, ts.URL+"/login",
			map[string]string{"email": "alice@example.com", "password": "S3cret!!"}, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("login: %d %s", resp.StatusCode, string(body))
		}
		var lr struct {
			AccessToken string `json:"access_token"`
		}
		_ = json.Unmarshal(body, &lr)
		access = lr.AccessToken
	}

	// POST /items: пустой enc_blob -> 400
	{
		resp, body := postJSON(t, httpc, ts.URL+"/items",
			map[string]any{"enc_blob": "", "meta_data": "X"}, access)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("create empty enc_blob: want 400, got %d (%s)", resp.StatusCode, string(body))
		}
	}

	// GET /items/{id}: not found -> 404
	{
		resp, body := getJSON(t, httpc, ts.URL+"/items/00000000-0000-0000-0000-000000000000", access)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("get 404: want 404, got %d (%s)", resp.StatusCode, string(body))
		}
	}

	// PUT /items/{id} без полей -> 400 (nothing to update)
	{
		// сначала создадим валидный элемент
		enc := base64.StdEncoding.EncodeToString([]byte("dummy"))
		resp, body := postJSON(t, httpc, ts.URL+"/items",
			map[string]any{"enc_blob": enc, "meta_data": "A"}, access)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create: %d %s", resp.StatusCode, string(body))
		}
		var idr struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(body, &idr)

		resp, body = putJSON(t, httpc, ts.URL+"/items/"+idr.ID, map[string]any{}, access)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("put nothing: want 400, got %d (%s)", resp.StatusCode, string(body))
		}
	}
}
