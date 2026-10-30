package call

import (
	"os"
	"testing"
)

func TestLoadInsightCalCredentials(t *testing.T) {
	t.Setenv("INSIGHT_CAL_CLIENT_ID_DEV", "dev-client")
	t.Setenv("INSIGHT_CAL_CLIENT_SECRET_DEV", "dev-secret")
	t.Setenv("INSIGHT_CAL_CLIENT_ID_UAT", "uat-client")
	t.Setenv("INSIGHT_CAL_CLIENT_SECRET_UAT", "uat-secret")
	t.Setenv("INSIGHT_CAL_CLIENT_ID_PROD", "prod-client")
	t.Setenv("INSIGHT_CAL_CLIENT_SECRET_PROD", "prod-secret")
	t.Setenv("CLIENT_CREDENTIAL", "client_credentials")
	t.Setenv("SCOPE", "https://graph.windows.net/.default")

	tests := []struct {
		env            string
		wantClientID   string
		wantClientSecret string
	}{
		{"dev", "dev-client", "dev-secret"},
		{"uat", "uat-client", "uat-secret"},
		{"prod", "prod-client", "prod-secret"},
	}

	for _, tt := range tests {
		creds, err := LoadInsightCalCredentials(tt.env)
		if err != nil {
			t.Fatalf("LoadInsightCalCredentials(%q) error: %v", tt.env, err)
		}
		if creds.ClientID != tt.wantClientID {
			t.Fatalf("env %q ClientID = %q, want %q", tt.env, creds.ClientID, tt.wantClientID)
		}
		if creds.ClientSecret != tt.wantClientSecret {
			t.Fatalf("env %q ClientSecret = %q, want %q", tt.env, creds.ClientSecret, tt.wantClientSecret)
		}
		if creds.GrantType != "client_credentials" {
			t.Fatalf("env %q GrantType = %q, want client_credentials", tt.env, creds.GrantType)
		}
	}
}

func TestLoadInsightCalCredentialsUnsupportedEnv(t *testing.T) {
	_, err := LoadInsightCalCredentials("staging")
	if err == nil {
		t.Fatal("expected error for unsupported env")
	}
}

func TestLoadInsightCalCredentialsMissingSecret(t *testing.T) {
	t.Setenv("INSIGHT_CAL_CLIENT_ID_DEV", "dev-client")
	_ = os.Unsetenv("INSIGHT_CAL_CLIENT_SECRET_DEV")

	_, err := LoadInsightCalCredentials("dev")
	if err == nil {
		t.Fatal("expected error for missing secret")
	}
}
