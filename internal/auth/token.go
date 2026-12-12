package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	cfg "deploy_template/internal"
)

// EnsureAccessToken returns a valid access token, refreshing it when expired.
func EnsureAccessToken() (string, error) {

	// Get environment variables
	accessToken := strings.TrimSpace(os.Getenv("ACCESS_TOKEN"))
	refreshToken := strings.TrimSpace(os.Getenv("REFRESH_TOKEN"))

	// Check if access token is expired
	if accessToken != "" && !isTokenExpired(accessToken) {
		return accessToken, nil
	}
	if refreshToken == "" {
		if accessToken == "" {
			return "", fmt.Errorf("ACCESS_TOKEN is missing; run `deploy-cli login <projectEnv> <region>` first")
		}
		return accessToken, nil
	}

	// Create login settings
	settings, err := loginSettingsForRefresh(accessToken)
	if err != nil {
		return "", err
	}

	// Refresh token
	pair, err := RefreshTokens(refreshToken, settings)
	if err != nil {
		return "", err
	}

	// Update the .env file with access token and refresh token
	updates := map[string]string{"ACCESS_TOKEN": pair.AccessToken}
	if pair.RefreshToken != "" {
		updates["REFRESH_TOKEN"] = pair.RefreshToken
	}
	if err := UpdateEnvFile(".env", updates); err != nil {
		return "", err
	}

	_ = os.Setenv("ACCESS_TOKEN", pair.AccessToken)
	if pair.RefreshToken != "" {
		_ = os.Setenv("REFRESH_TOKEN", pair.RefreshToken)
	}

	return pair.AccessToken, nil
}

// RefreshTokens exchanges a refresh token for new access and refresh tokens.
func RefreshTokens(refreshToken string, settings LoginSettings) (TokenPair, error) {

	// Prepare and call the API for refreshing the token
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", settings.TenantID)
	form := url.Values{}
	form.Set("client_id", settings.ClientID)
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	form.Set("scope", strings.Join(settings.Scopes, " "))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return TokenPair{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return TokenPair{}, fmt.Errorf("refresh token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return TokenPair{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return TokenPair{}, fmt.Errorf("refresh token failed (%s): %s", resp.Status, string(body))
	}

	// Construct the pair with access token and refresh token
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return TokenPair{}, fmt.Errorf("decode refresh response: %w", err)
	}
	if tokenResp.AccessToken == "" {
		return TokenPair{}, fmt.Errorf("refresh response missing access_token")
	}

	pair := TokenPair{AccessToken: tokenResp.AccessToken, RefreshToken: tokenResp.RefreshToken}
	if pair.RefreshToken == "" {
		pair.RefreshToken = refreshToken
	}
	return pair, nil
}

// Construct login setting object
func loginSettingsForRefresh(accessToken string) (LoginSettings, error) {
	if accessToken != "" {
		settings, err := SettingsFromAccessToken(accessToken, nil)
		if err == nil {
			return settings, nil
		}
	}

	cfg.LoadEnv()

	projectEnv := strings.TrimSpace(os.Getenv("DEPLOY_PROJECT_ENV"))
	region := strings.TrimSpace(os.Getenv("DEPLOY_REGION"))
	if projectEnv == "" {
		projectEnv = "dev"
	}
	if region == "" {
		region = "asia"
	}

	config := cfg.LoadConfig(projectEnv, region)
	scopes := config.Login.Scopes
	if len(scopes) == 0 {
		scopes = defaultScopes()
	}

	tenantID := strings.TrimSpace(config.Login.TenantID)
	if tenantID == "" {
		tenantID = ParseTenantFromAuthURL(config.AuthUrl)
	}
	if tenantID == "" {
		tenantID = strings.TrimSpace(os.Getenv("DEPLOY_TENANT_ID"))
	}

	clientID := strings.TrimSpace(config.Login.ClientID)
	if clientID == "" {
		clientID = strings.TrimSpace(os.Getenv("DEPLOY_CLIENT_ID"))
	}

	if tenantID == "" || clientID == "" {
		return LoginSettings{}, fmt.Errorf("cannot refresh token without a valid ACCESS_TOKEN; run `deploy-cli login <projectEnv> <region>` again")
	}

	return LoginSettings{
		TenantID: tenantID,
		ClientID: clientID,
		Scopes:   scopes,
	}, nil
}

// Check if access token is expired
func isTokenExpired(token string) bool {
	claims, err := decodeJWTClaims(token)
	if err != nil {
		return true
	}

	raw, ok := claims["exp"]
	if !ok {
		return true
	}

	var exp int64
	if err := json.Unmarshal(raw, &exp); err != nil || exp == 0 {
		return true
	}
	return time.Now().Unix() >= exp-60
}
