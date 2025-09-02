package commands

import (
	"errors"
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

type me struct {
	UserID string `json:"user_id"`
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

	tokens, tokenErr := getTokens(cl, email, &pw)
	if tokenErr != nil {
		return tokenErr
	}

	user, userErr := getUser(cl, tokens)
	if userErr != nil {
		return userErr
	}

	// save localcfg
	cfg, err := localcfg.Load()
	if err != nil {
		return err
	}
	cfg.ServerURL = strings.TrimRight(serverURL, "/")
	localcfg.SetTokens(cfg, tokens.AccessToken, tokens.RefreshToken, user.UserID)
	if err := localcfg.Save(cfg); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	fmt.Println("Logged in. Tokens saved to config.")
	return nil
}

func getUser(cl *httpx.Client, tokens *loginResp) (*me, error) {
	var user me
	_ = cl.DoJSON(http.MethodGet, "/me", nil, &user)

	if user.UserID == "" {
		if sub := parseSubFromJWT(tokens.AccessToken); sub != "" {
			user.UserID = sub
		}
	}
	return &user, nil
}

func getTokens(cl *httpx.Client, email *string, pw *string) (*loginResp, error) {
	var tokens loginResp
	if err := cl.DoJSON(http.MethodPost, "/login",
		map[string]string{"email": *email, "password": *pw},
		&tokens,
	); err != nil {
		return nil, errors.Join(errors.New("login failed: "), err)
	}
	if tokens.AccessToken == "" {
		return nil, errors.New("empty access_token")
	}
	return &tokens, nil
}
