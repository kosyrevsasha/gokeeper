// Package httpx provides an HTTP client for interacting with the GoKeeper
// server API. It handles Authorization headers, automatic access token
// refresh on 401, and request retry.
package httpx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"kosyrevsasha/gokeeper/client/localcfg"
)

// Client wraps a base server URL, a http.Client, and local configuration.
// It is used by CLI commands for consistent JSON HTTP requests.
type Client struct {
	base string       // serverURL без завершающего слеша
	http *http.Client // можно подменять в тестах
	cfg  *localcfg.Config
}

// New creates a new Client using the given server URL and local configuration.
func New(serverURL string) (*Client, error) {
	cfg, err := localcfg.Load()
	if err != nil {
		return nil, err
	}
	base := serverURL
	if base == "" {
		base = cfg.ServerURL
	}
	base = strings.TrimRight(base, "/")
	return &Client{
		base: base,
		http: http.DefaultClient,
		cfg:  cfg,
	}, nil
}

// DoJSON performs an HTTP request with a JSON body and/or parses a JSON
// response. On 401, it refreshes the access token once and retries.
func (c *Client) DoJSON(method, p string, reqBody any, respBody any) error {
	// 1-й проход
	_, data, status, err := c.doOnce(method, p, reqBody)
	if err != nil {
		return err
	}
	if status != http.StatusUnauthorized {
		return c.handleResponse(status, data, respBody)
	}

	// 401 → пробуем рефреш
	if c.cfg.RefreshToken == "" {
		return fmt.Errorf("unauthorized (no refresh token)")
	}
	if err := c.refresh(); err != nil {
		return fmt.Errorf("refresh failed: %w", err)
	}

	// повтор запроса с новым access token
	_, data, status, err = c.doOnce(method, p, reqBody)
	if err != nil {
		return err
	}
	return c.handleResponse(status, data, respBody)
}

func (c *Client) doOnce(method, p string, reqBody any) (*http.Response, []byte, int, error) {
	u, err := joinURL(c.base, p)
	if err != nil {
		return nil, nil, 0, err
	}

	var body io.Reader
	if reqBody != nil {
		bs, err := json.Marshal(reqBody)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("encode body: %w", err)
		}
		body = bytes.NewReader(bs)
	}

	req, _ := http.NewRequest(method, u, body)
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cfg.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.AccessToken)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, 0, err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	return resp, data, resp.StatusCode, nil
}

func (c *Client) handleResponse(status int, data []byte, out any) error {
	if status < 200 || status >= 300 {
		// вернём тело сервера в ошибке для наглядности
		return fmt.Errorf("server: %d %s", status, strings.TrimSpace(string(data)))
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	return nil
}

func (c *Client) refresh() error {
	type refreshResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"` // может прийти новый; если пуст — оставим старый
		ExpiresIn    int64  `json:"expires_in"`
	}

	if c.cfg.RefreshToken == "" {
		return fmt.Errorf("unauthorized (no refresh token)")
	}

	_, data, status, err := c.doOnce(http.MethodPost, "/token/refresh",
		map[string]string{"refresh_token": c.cfg.RefreshToken},
	)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("server: %d %s", status, strings.TrimSpace(string(data)))
	}

	var rr refreshResp
	if err := json.Unmarshal(data, &rr); err != nil {
		return fmt.Errorf("decode refresh: %w", err)
	}
	if rr.AccessToken == "" {
		return fmt.Errorf("refresh response missing access_token")
	}

	// если сервер ротирует refresh_token — обновим; если нет, оставим текущий
	newRT := c.cfg.RefreshToken
	if rr.RefreshToken != "" {
		newRT = rr.RefreshToken
	}

	localcfg.SetTokens(c.cfg, rr.AccessToken, newRT, c.cfg.UserID)
	if err := localcfg.Save(c.cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	return nil
}

func joinURL(base, p string) (string, error) {
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		return p, nil
	}
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	// отделяем путь от query
	if i := strings.IndexByte(p, '?'); i >= 0 {
		u.Path = path.Join(u.Path, p[:i])
		u.RawQuery = p[i+1:]
	} else {
		u.Path = path.Join(u.Path, p)
		u.RawQuery = ""
	}
	return u.String(), nil
}
