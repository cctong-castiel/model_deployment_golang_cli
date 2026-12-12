package cli

import (
	"fmt"
	"log"
	"os"

	cfg "deploy_template/internal"
	api "deploy_template/internal/apiClient"
	call "deploy_template/internal/deploy"
)

// RunInsightCal triggers insight calculation for each business unit using Azure AD client credentials.
func RunInsightCal(mr int, env string, region string) error {
	log.Println("Load environment variables")
	cfg.LoadEnv()

	creds, err := call.LoadInsightCalCredentials(env)
	if err != nil {
		return err
	}

	log.Println("Load configuration")
	config := cfg.LoadConfig(env, region)
	projectEnv := config.ProjectEnv
	baseUrl := config.BaseUrl
	authUrl := config.AuthUrl
	businessUnits := config.BusinessUnits
	fmt.Printf("authUrl: %s\n", authUrl)
	fmt.Printf("insight cal client env: %s\n", env)
	fmt.Printf("scope: %s\n", creds.Scope)
	fmt.Printf("businessUnits: %v\n", businessUnits)

	log.Println("Initialize the HTTP clients")
	client := api.NewClient(baseUrl)

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	log.Println("Check business units")
	if len(businessUnits) == 0 {
		return fmt.Errorf("at least one business_unit is required when run_mec is true")
	}

	accessToken, err := call.AuthenticateInsightCal(authUrl, creds)
	if err != nil {
		return err
	}

	client.SetHeader("Authorization", "Bearer "+accessToken)
	client.SetHeader("Content-Type", "application/json")

	conclusion := ""
	for _, bu := range businessUnits {
		log.Printf("Creating Insight Calculation API for business unit: %s", bu)
		insightCalRes, err := call.CallInsightCal(config, dir, projectEnv, bu, client, &mr)
		if err != nil {
			return fmt.Errorf("called Insight Calculation API for business unit %s: %w", bu, err)
		}
		conclusion += fmt.Sprintf("Business Unit: %s, Insight Calculation Exec ID: %d, Callback Token: %s\n", bu, insightCalRes.AnonymousModelExecID, insightCalRes.CallbackToken)
	}
	fmt.Println(conclusion)

	return nil
}
