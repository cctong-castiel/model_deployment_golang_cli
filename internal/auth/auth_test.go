package auth

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cfg "deploy_template/internal"
)

func TestDEPLOYURLFromConfig(t *testing.T) {
	url, err := deployURLFromConfig(cfg.Config{WebUrl: "https://deploy.example/webui/data-science-factory/login"}, "dev", "asia")
	if err != nil {
		t.Fatalf("deployURLFromConfig() error: %v", err)
	}
	if url != "https://deploy.example/data-science-factory" {
		t.Fatalf("deployURLFromConfig() = %q, want DEPLOY URL from base_url", url)
	}

	_, err = deployURLFromConfig(cfg.Config{}, "dev", "asia")
	if err == nil {
		t.Fatal("expected error when base_url is missing")
	}
}

func TestIsTokenExpired(t *testing.T) {
	future := makeSampleJWT(map[string]any{"exp": 9999999999})
	if isTokenExpired(future) {
		t.Fatal("expected future token to be valid")
	}

	past := makeSampleJWT(map[string]any{"exp": 1})
	if !isTokenExpired(past) {
		t.Fatal("expected expired token to require refresh")
	}
}

func TestParseTenantFromAuthURL(t *testing.T) {
	authURL := "https://login.microsoftonline.com/07XXXXX-3cca-4ecb-XXXX-3X8aXXXXXc/oauth2/v2.0/token"
	got := ParseTenantFromAuthURL(authURL)
	want := "07XXXXX-3cca-4ecb-XXXX-3X8aXXXXXc"
	if got != want {
		t.Fatalf("ParseTenantFromAuthURL() = %q, want %q", got, want)
	}
}

func TestSettingsFromAccessToken(t *testing.T) {
	token := makeSampleJWT(map[string]any{
		"iss": "https://login.microsoftonline.com/tenant-from-token/v2.0",
		"azp": "client-from-token",
		"exp": 9999999999,
	})

	settings, err := SettingsFromAccessToken(token, nil)
	if err != nil {
		t.Fatalf("SettingsFromAccessToken() error: %v", err)
	}
	if settings.TenantID != "tenant-from-token" {
		t.Fatalf("TenantID = %q, want tenant-from-token", settings.TenantID)
	}
	if settings.ClientID != "client-from-token" {
		t.Fatalf("ClientID = %q, want client-from-token", settings.ClientID)
	}
	if len(settings.Scopes) == 0 {
		t.Fatal("expected default scopes")
	}
}

func TestSettingsFromAccessTokenEnvFallback(t *testing.T) {
	t.Setenv("DEPLOY_TENANT_ID", "tenant-from-env")
	t.Setenv("DEPLOY_CLIENT_ID", "client-from-env")

	token := makeSampleJWT(map[string]any{"exp": 9999999999})

	settings, err := SettingsFromAccessToken(token, nil)
	if err != nil {
		t.Fatalf("SettingsFromAccessToken() error: %v", err)
	}
	if settings.TenantID != "tenant-from-env" {
		t.Fatalf("TenantID = %q, want tenant-from-env", settings.TenantID)
	}
	if settings.ClientID != "client-from-env" {
		t.Fatalf("ClientID = %q, want client-from-env", settings.ClientID)
	}
}

func TestSettingsFromAccessTokenMissingCredentials(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	_ = os.Unsetenv("DEPLOY_TENANT_ID")
	_ = os.Unsetenv("DEPLOY_CLIENT_ID")

	token := makeSampleJWT(map[string]any{"exp": 9999999999})
	_, err := SettingsFromAccessToken(token, nil)
	if err == nil {
		t.Fatal("expected error when tenant and client cannot be resolved")
	}
}

func TestUpdateEnvFilePreservesOtherKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	initial := "INSIGHT_CAL_CLIENT_ID=abc\nACCESS_TOKEN=old\n"
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatalf("write initial env: %v", err)
	}

	if err := UpdateEnvFile(path, map[string]string{
		"ACCESS_TOKEN":  "new-token",
		"REFRESH_TOKEN": "refresh-token",
	}); err != nil {
		t.Fatalf("UpdateEnvFile() error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read env: %v", err)
	}
	content := string(data)
	if !containsAll(content, "INSIGHT_CAL_CLIENT_ID=abc", "ACCESS_TOKEN=new-token", "REFRESH_TOKEN=refresh-token") {
		t.Fatalf("unexpected .env content:\n%s", content)
	}
	if contains(content, "ACCESS_TOKEN=old") {
		t.Fatal("old ACCESS_TOKEN should be replaced")
	}
}

func makeSampleJWT(claims map[string]any) string {
	payload, err := json.Marshal(claims)
	if err != nil {
		panic(err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return "header." + encoded + ".signature"
}

func containsAll(s string, parts ...string) bool {
	for _, part := range parts {
		if !contains(s, part) {
			return false
		}
	}
	return true
}

func contains(s, part string) bool {
	return strings.Contains(s, part)
}
