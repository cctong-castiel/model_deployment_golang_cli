package auth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	tenantFromAuthURL   = regexp.MustCompile(`login\.microsoftonline\.com/([^/]+)/`)
	tenantFromIssuer    = regexp.MustCompile(`login\.microsoftonline\.com/([^/]+)/`)
	stsTenantFromIssuer = regexp.MustCompile(`sts\.windows\.net/([^/]+)/`)
)

// LoginSettings holds Azure AD parameters derived from an existing access token.
type LoginSettings struct {
	TenantID string
	ClientID string
	Scopes   []string
}

// SettingsFromAccessToken extracts Azure AD tenant and client IDs from a JWT access
// token issued after DEPLOY website SSO. Refresh requests reuse the same app registration
// embedded in the token, so DEPLOY_CLIENT_ID and DEPLOY_TENANT_ID are not required.
func SettingsFromAccessToken(accessToken string, scopes []string) (LoginSettings, error) {
	// Decode the JWT token
	claims, err := decodeJWTClaims(accessToken)
	if err != nil {
		return LoginSettings{}, fmt.Errorf("parse access token: %w", err)
	}

	// Get tenantID
	tenantID := tenantFromClaims(claims)
	if tenantID == "" {
		tenantID = strings.TrimSpace(os.Getenv("DEPLOY_TENANT_ID"))
	}
	if tenantID == "" {
		return LoginSettings{}, fmt.Errorf("could not determine tenant ID from access token; paste a fresh token from DEPLOY or set DEPLOY_TENANT_ID")
	}

	// Get clientID
	clientID := clientIDFromClaims(claims)
	if clientID == "" {
		clientID = strings.TrimSpace(os.Getenv("DEPLOY_CLIENT_ID"))
	}
	if clientID == "" {
		return LoginSettings{}, fmt.Errorf("could not determine client ID from access token; paste a fresh token from DEPLOY or set DEPLOY_CLIENT_ID")
	}

	// Set Scopes
	resolvedScopes := scopes
	if len(resolvedScopes) == 0 {
		resolvedScopes = defaultScopes()
	}

	return LoginSettings{
		TenantID: tenantID,
		ClientID: clientID,
		Scopes:   resolvedScopes,
	}, nil
}

// ParseTenantFromAuthURL extracts the tenant ID from an Azure AD token endpoint URL.
func ParseTenantFromAuthURL(authURL string) string {
	match := tenantFromAuthURL.FindStringSubmatch(authURL)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

func defaultScopes() []string {
	return []string{
		"openid",
		"profile",
		"offline_access",
		"User.Read",
	}
}

func decodeJWTClaims(token string) (map[string]json.RawMessage, error) {
	// Split the JWT on "." separator
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("token is not a JWT")
	}

	// Get the payload part
	payload := parts[1]
	if m := len(payload) % 4; m != 0 {
		payload += strings.Repeat("=", 4-m)
	}

	// Decode the payload part
	decoded, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(payload)
		if err != nil {
			return nil, fmt.Errorf("decode JWT payload: %w", err)
		}
	}

	// return the decoded part
	var claims map[string]json.RawMessage
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return nil, fmt.Errorf("decode JWT claims: %w", err)
	}
	return claims, nil
}

func tenantFromClaims(claims map[string]json.RawMessage) string {
	issuer := claimString(claims, "iss")
	if issuer == "" {
		return ""
	}
	if match := tenantFromIssuer.FindStringSubmatch(issuer); len(match) >= 2 {
		return match[1]
	}
	if match := stsTenantFromIssuer.FindStringSubmatch(issuer); len(match) >= 2 {
		return match[1]
	}
	return ""
}

func clientIDFromClaims(claims map[string]json.RawMessage) string {
	for _, key := range []string{"azp", "appid", "client_id"} {
		if value := claimString(claims, key); value != "" {
			return value
		}
	}
	return ""
}

func claimString(claims map[string]json.RawMessage, key string) string {
	raw, ok := claims[key]
	if !ok || len(raw) == 0 {
		return ""
	}

	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return strings.TrimSpace(value)
	}
	return ""
}
