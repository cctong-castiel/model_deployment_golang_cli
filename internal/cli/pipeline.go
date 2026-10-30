package cli

import (
	"fmt"
	"log"

	cfg "dsia_template/internal"
	api "dsia_template/internal/apiClient"
	"dsia_template/internal/auth"
	call "dsia_template/internal/dsia"
)

// RunPipeline triggers pipeline runs for the given MEC IDs.
func RunPipeline(mecIDs []int, env string, region string) error {
	cfg.LoadEnv()
	accessToken, err := auth.EnsureAccessToken()
	if err != nil {
		return err
	}

	config := cfg.LoadConfig(env, region)
	baseUrl := config.BaseUrl
	pipelineParams := config.PipelineParams

	if len(mecIDs) == 0 {
		return fmt.Errorf("no valid mecIDs provided")
	}
	fmt.Println("mecIDs: ", mecIDs)

	client := api.NewClient(baseUrl)
	client.SetHeader("Authorization", "Bearer "+accessToken)
	client.SetHeader("Content-Type", "application/json")

	log.Println("Running MEC Pipeline")

	conclusion := ""
	for _, mecId := range mecIDs {
		log.Printf("Creating Pipeline for mecID: %d", mecId)
		pipelineParams.ModelExecutionConfigID = mecId
		pipelineId, err := call.CreatePipeline(client, pipelineParams.ToPipelineQuery())
		if err != nil {
			return fmt.Errorf("create pipeline for mecID %d: %w", mecId, err)
		}
		conclusion += fmt.Sprintf("Completed Pipeline ID: %d for mecID: %d\n", pipelineId, mecId)
	}
	fmt.Println(conclusion)

	return nil
}
