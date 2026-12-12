package cli

import (
	"fmt"
	"log"
	"os"

	cfg "deploy_template/internal"
	api "deploy_template/internal/apiClient"
	"deploy_template/internal/auth"
	call "deploy_template/internal/deploy"
)

// RunE2E runs the full MR -> MEC -> Pipeline flow for each business unit.
func RunE2E(task string, env string, region string) error {
	cfg.LoadEnv()
	accessToken, err := auth.EnsureAccessToken()
	if err != nil {
		return err
	}

	config := cfg.LoadConfig(env, region)
	projectEnv := config.ProjectEnv
	baseUrl := config.BaseUrl
	businessUnits := config.BusinessUnits
	pipelineParams := config.PipelineParams

	client := api.NewClient(baseUrl)
	client.SetHeader("Authorization", "Bearer "+accessToken)
	client.SetHeader("Content-Type", "application/json")

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	log.Println("Running end to end (MR -> MEC -> Pipeline)")
	if len(businessUnits) == 0 {
		return fmt.Errorf("at least one business_unit is required when run_mec is true")
	}

	log.Println("Creating MR")
	mrId, err := call.CreateMr(config, dir, projectEnv, task, region, client)
	if err != nil {
		return fmt.Errorf("create mr: %w", err)
	}
	log.Printf("Completed MR creation")

	conclusion := ""
	for _, bu := range businessUnits {
		log.Printf("Creating MEC for business unit: %s", bu)
		mecId, err := call.CreateMec(config, dir, projectEnv, bu, client, &mrId)
		if err != nil {
			return fmt.Errorf("create mec for business unit %s: %w", bu, err)
		}
		log.Printf("Completed MEC creation for business unit: %s", bu)

		log.Printf("Creating Pipeline for business unit: %s", bu)
		pipelineParams.ModelExecutionConfigID = mecId
		pipelineId, err := call.CreatePipeline(client, pipelineParams.ToPipelineQuery())
		if err != nil {
			return fmt.Errorf("create pipeline for business unit %s: %w", bu, err)
		}
		log.Printf("Completed Pipeline creation for business unit: %s", bu)
		conclusion += fmt.Sprintf("MR ID: %d, Business Unit: %s, MEC ID: %d, Pipeline ID: %d\n", mrId, bu, mecId, pipelineId)
	}
	fmt.Println(conclusion)

	return nil
}
