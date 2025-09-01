package commands

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"

	"kosyrevsasha/gokeeper/client/httpx"
	"kosyrevsasha/gokeeper/client/localcfg"
)

type loginResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Login authenticates the user with the server, saves the received
// access/refresh tokens, and optionally the user ID to the local config.
func Login(serverURL string) error {
	fs := flag.NewFlagSet("login", flag.ExitOnError)
	email := fs.String("email", "", "email")
	password := fs.String("password", "", "password")
	fs.Parse(os.Args[2:])

	if strings.TrimSpace(*email) == "" {
		return fmt.Errorf("--email is required")
	}

	pw := *password
	if pw == "" {
		fmt.Print("Password: ")
		b, err := localcfg.ReadPasswordStdin()
		if err != nil {
			return err
		}
		pw = string(b)
	}

	cl, err := httpx.New(serverURL)
	if err != nil {
		return err
	}

	var tokens loginResp
	if err := cl.DoJSON(http.MethodPost, "/login",
		map[string]string{"email": *email, "password": pw},
		&tokens,
	); err != nil {
		return fmt.Errorf("login failed: %w", err)
	}
	if tokens.AccessToken == "" {
		return fmt.Errorf("empty access_token")
	}

	// get user_id
	var me struct {
		UserID string `json:"user_id"`
	}
	_ = cl.DoJSON(http.MethodGet, "/me", nil, &me)

	if me.UserID == "" {
		if sub := parseSubFromJWT(tokens.AccessToken); sub != "" {
			me.UserID = sub
		}
	}

	// save localcfg
	cfg, err := localcfg.Load()
	if err != nil {
		return err
	}
	cfg.ServerURL = strings.TrimRight(serverURL, "/")
	localcfg.SetTokens(cfg, tokens.AccessToken, tokens.RefreshToken, me.UserID)
	if err := localcfg.Save(cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	fmt.Println("Logged in. Tokens saved to config.")
	return nil
}
