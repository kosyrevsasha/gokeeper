package main_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

func TestHandlers_Flow_AllEndpoints(t *testing.T) {
	db := mustDB(t)
	resetDB(t, db)
	ts, httpc := srv(t, db)

	// register
	{
		resp, body := postJSON(t, httpc, ts.URL+"/register",
			map[string]string{"email": "alice@example.com", "password": "S3cret!!"}, "")
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
			t.Fatalf("register: %d %s", resp.StatusCode, string(body))
		}
	}

	// login
	var access, refresh string
	var userID string
	{
		resp, body := postJSON(t, httpc, ts.URL+"/login",
			map[string]string{"email": "alice@example.com", "password": "S3cret!!"}, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("login: %d %s", resp.StatusCode, string(body))
		}
		var lr struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			ExpiresIn    int64  `json:"expires_in"`
		}
		if err := json.Unmarshal(body, &lr); err != nil || lr.AccessToken == "" {
			t.Fatalf("login decode: %v body=%s", err, string(body))
		}
		access, refresh = lr.AccessToken, lr.RefreshToken
	}

	// me
	{
		resp, body := getJSON(t, httpc, ts.URL+"/me", access)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("me: %d %s", resp.StatusCode, string(body))
		}
		var me struct {
			UserID string `json:"user_id"`
		}
		_ = json.Unmarshal(body, &me)
		if me.UserID == "" {
			t.Fatalf("me: empty user_id")
		}
		userID = me.UserID
	}

	// create 7 items
	enc := base64.StdEncoding.EncodeToString([]byte("dummy-ciphertext"))
	ids := make([]string, 0, 7)
	for i := 0; i < 7; i++ {
		meta := "Item " + strconv.Itoa(i)
		resp, body := postJSON(t, httpc, ts.URL+"/items",
			map[string]any{"enc_blob": enc, "meta_data": meta}, access)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create[%d]: %d %s", i, resp.StatusCode, string(body))
		}
		var idr struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(body, &idr)
		ids = append(ids, idr.ID)
	}

	// list page 1
	{
		resp, body := getJSON(t, httpc, ts.URL+"/items?limit=5&offset=0", access)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("list page1: %d %s", resp.StatusCode, string(body))
		}
		var out struct {
			Items  []map[string]any `json:"items"`
			Total  int64            `json:"total"`
			Limit  int              `json:"limit"`
			Offset int              `json:"offset"`
		}
		_ = json.Unmarshal(body, &out)
		if out.Total != 7 || out.Limit != 5 || out.Offset != 0 {
			t.Fatalf("list page1 mismatch: %+v", out)
		}
	}

	// filter by meta_contains
	var targetID string
	{
		resp, body := getJSON(t, httpc, ts.URL+"/items?meta_contains=tem%206", access)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("filter: %d %s", resp.StatusCode, string(body))
		}
		var out struct {
			Items []map[string]any `json:"items"`
		}
		_ = json.Unmarshal(body, &out)
		if len(out.Items) != 1 {
			t.Fatalf("filter expected 1, got %d", len(out.Items))
		}
		targetID, _ = out.Items[0]["id"].(string)
		if targetID == "" {
			t.Fatalf("filter: empty id")
		}
	}

	// get one
	{
		resp, body := getJSON(t, httpc, ts.URL+"/items/"+targetID, access)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("get: %d %s", resp.StatusCode, string(body))
		}
	}

	// update meta
	{
		resp, body := putJSON(t, httpc, ts.URL+"/items/"+targetID,
			map[string]any{"meta_data": "Renamed"}, access)
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("put: %d %s", resp.StatusCode, string(body))
		}
	}

	// delete
	{
		resp := delReq(t, httpc, ts.URL+"/items/"+targetID, access)
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("delete: %d", resp.StatusCode)
		}
	}

	// refresh
	{
		resp, body := postJSON(t, httpc, ts.URL+"/token/refresh",
			map[string]string{
				"refresh_token": refresh,
				"user_id":       userID,
			}, "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("refresh: %d %s", resp.StatusCode, string(body))
		}
		var rr struct {
			AccessToken string `json:"access_token"`
		}
		_ = json.Unmarshal(body, &rr)
		if rr.AccessToken == "" {
			t.Fatalf("refresh: empty access_token")
		}
	}
}
