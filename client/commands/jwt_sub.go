package commands

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// ParseSubFromJWT extracts the "sub" claim from a JWT without verifying
// its signature. Used as a fallback to determine the user ID after login.
func parseSubFromJWT(tok string) string {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var m map[string]any
	if json.Unmarshal(payload, &m) != nil {
		return ""
	}
	if s, _ := m["sub"].(string); s != "" {
		return s
	}
	return ""
}
