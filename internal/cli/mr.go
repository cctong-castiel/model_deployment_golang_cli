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

// RunMR creates a Model Registration for the given task, env, and region.
func RunMR(task string, env string, region string) error {
	cfg.LoadEnv()
	accessToken, err := auth.EnsureAccessToken()
	if err != nil {
		return err
	}

	config := cfg.LoadConfig(env, region)
	projectEnv := config.ProjectEnv
	baseUrl := config.BaseUrl

	client := apiClient.NewClient(baseUrl)
	client.SetHeader("Authorization", "Bearer "+accessToken)
	client.SetHeader("Content-Type", "application/json")

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	log.Println("Running MR only")
	mrId, err := call.CreateMr(config, dir, projectEnv, task, region, client)
	if err != nil {
		return fmt.Errorf("create mr: %w", err)
	}
	fmt.Printf("MR ID: %d\n", mrId)

	return nil
}
