package cli

import (
	"fmt"
	"log"
	"os"

	cfg "dsia_template/internal"
	"dsia_template/internal/apiClient"
	"dsia_template/internal/auth"
	call "dsia_template/internal/dsia"
)

// RunMEC creates Model Execution Configs for each business unit using the given MR ID.
func RunMEC(mr int, env string, region string) error {
	cfg.LoadEnv()
	accessToken, err := auth.EnsureAccessToken()
	if err != nil {
		return err
	}

	config := cfg.LoadConfig(env, region)
	projectEnv := config.ProjectEnv
	baseUrl := config.BaseUrl
	businessUnits := config.BusinessUnits

	client := apiClient.NewClient(baseUrl)
	client.SetHeader("Authorization", "Bearer "+accessToken)
	client.SetHeader("Content-Type", "application/json")

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	log.Println("Running MEC only")
	if len(businessUnits) == 0 {
		return fmt.Errorf("at least one business_unit is required when run_mec is true")
	}

	for _, bu := range businessUnits {
		log.Printf("Creating MEC for business unit: %s", bu)
		mecId, err := call.CreateMec(config, dir, projectEnv, bu, client, &mr)
		if err != nil {
			return fmt.Errorf("create mec for business unit %s: %w", bu, err)
		}
		fmt.Printf("Business Unit: %s, MEC ID: %d\n", bu, mecId)
	}

	return nil
}
