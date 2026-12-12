package call

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	cfg "deploy_template/internal"
	"deploy_template/internal/apiClient"
	api "deploy_template/internal/apiClient"
)

type InsightCal struct{}

// InsightCalCredentials holds Azure AD client credentials for insight calculation.
type InsightCalCredentials struct {
	ClientID     string
	ClientSecret string
	GrantType    string
	Scope        string
}

// LoadInsightCalCredentials reads env-specific client credentials from the environment.
// Expects INSIGHT_CAL_CLIENT_ID_<ENV> and INSIGHT_CAL_CLIENT_SECRET_<ENV>
// where ENV is DEV, UAT, or PROD (derived from projectEnv).
func LoadInsightCalCredentials(projectEnv string) (InsightCalCredentials, error) {
	envKey, err := insightCalEnvKey(projectEnv)
	if err != nil {
		return InsightCalCredentials{}, err
	}

	clientID := strings.TrimSpace(os.Getenv(fmt.Sprintf("INSIGHT_CAL_CLIENT_ID_%s", envKey)))
	clientSecret := strings.TrimSpace(os.Getenv(fmt.Sprintf("INSIGHT_CAL_CLIENT_SECRET_%s", envKey)))
	if clientID == "" {
		return InsightCalCredentials{}, fmt.Errorf("missing INSIGHT_CAL_CLIENT_ID_%s", envKey)
	}
	if clientSecret == "" {
		return InsightCalCredentials{}, fmt.Errorf("missing INSIGHT_CAL_CLIENT_SECRET_%s", envKey)
	}

	grantType := strings.TrimSpace(os.Getenv("CLIENT_CREDENTIAL"))
	if grantType == "" {
		grantType = "client_credentials"
	}
	scope := strings.TrimSpace(os.Getenv("SCOPE"))
	if scope == "" {
		return InsightCalCredentials{}, fmt.Errorf("missing SCOPE")
	}

	return InsightCalCredentials{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		GrantType:    grantType,
		Scope:        scope,
	}, nil
}

func insightCalEnvKey(projectEnv string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(projectEnv)) {
	case "dev":
		return "DEV", nil
	case "uat":
		return "UAT", nil
	case "prod":
		return "PROD", nil
	default:
		return "", fmt.Errorf("unsupported projectEnv %q for insight cal credentials; use dev, uat, or prod", projectEnv)
	}
}

// AuthenticateInsightCal obtains an Azure AD access token for insight calculation APIs.
func AuthenticateInsightCal(authURL string, creds InsightCalCredentials) (string, error) {
	authClient := apiClient.NewClient(authURL)
	authClient.SetParams(map[string]string{
		"client_id":     creds.ClientID,
		"client_secret": creds.ClientSecret,
		"grant_type":    creds.GrantType,
		"scope":         creds.Scope,
	})
	authClient.SetHeader("Content-Type", "application/x-www-form-urlencoded")

	response, err := authClient.Do(http.MethodPost, "", authClient.EncodeParams())
	if err != nil {
		return "", fmt.Errorf("Azure AD Authentication: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	fmt.Printf("Response Azure AD Authentication Status: %s\n", response.Status)
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to get Azure access token with status code (%s): %s", response.Status, string(body))
	}

	var tokenRes TokenResponse
	if err := json.Unmarshal(body, &tokenRes); err != nil {
		return "", fmt.Errorf("error parsing token JSON: %w", err)
	}
	if tokenRes.AccessToken == "" {
		return "", fmt.Errorf("Azure AD response missing access_token")
	}
	return tokenRes.AccessToken, nil
}

func LoadInsightCalBody(dir string, env string, bu string) (*MEC, error) {

	// Read the json file
	filepath := fmt.Sprintf("%s/config/%s/insight_cal_%s.json", dir, env, bu)
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("error reading json file: %w", err)
	}

	var insightCalConfig MEC
	if err := json.Unmarshal(data, &insightCalConfig); err != nil {
		return nil, fmt.Errorf("error unmarshalling json: %w", err)
	}

	return &insightCalConfig, nil
}

func CallInsightCal(config cfg.Config, dir string, projectEnv string, bu string, client *api.Client, mrId *int) (CreateInsightCalResponse, error) {
	// Call Azure AD authentication API

	// Load insight cal yaml
	insightCal, err := LoadInsightCalBody(dir, projectEnv, bu)
	if err != nil {
		return *ErrorInsightCalResponse(), err
	}

	// check if need to update mrId
	fmt.Printf("MR in CallInsightCal: %+v\n", *mrId)
	if mrId != nil {
		insightCal.ModelRegistrationID = *mrId
		fmt.Printf("MR != nil in CreateMec: %+v\n", insightCal.ModelRegistrationID)
	}

	// prepare insight cal api call
	insightCalJSON, err := json.Marshal(insightCal)
	if err != nil {
		return *ErrorInsightCalResponse(), err
	}
	response, err := client.Do(http.MethodPost, "/do-insights-calculation", insightCalJSON)
	if err != nil {
		return *ErrorInsightCalResponse(), fmt.Errorf("insightCal POST: %w", err)
	}

	// defer -> do the task right before the function ends
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return *ErrorInsightCalResponse(), err
	}
	fmt.Printf("Response Insight Cal Status: %s\n", response.Status)
	if response.StatusCode >= 400 {
		return *ErrorInsightCalResponse(), fmt.Errorf("insightCal HTTP %s: %s", response.Status, string(body))
	}

	// create entity response
	var r CreateInsightCalResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return *ErrorInsightCalResponse(), fmt.Errorf("decode mec response: %w", err)
	}

	return r, nil
}
