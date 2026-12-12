package call

import (
	api "deploy_template/internal/apiClient"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CreateSchedulesPipeline starts a pipeline run using query parameters from pipelineParams.
func CreateSchedulesPipeline(client *api.Client, pipelineParams map[string]string) (int, error) {
	client.SetParams(pipelineParams)
	response, err := client.Do(http.MethodPost, "/model-execution-schedules", nil)
	if err != nil {
		return 0, fmt.Errorf("pipeline POST: %w", err)
	}

	// defer -> do the task right before the function ends
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, err
	}
	if response.StatusCode >= 400 {
		return 0, fmt.Errorf("pipeline HTTP %s: %s", response.Status, string(body))
	}

	// create entity response
	var r CreateEntityResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return 0, fmt.Errorf("decode pipeline response: %w", err)
	}
	return r.ID, nil
}
