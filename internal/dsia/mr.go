package call

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	cfg "deploy_template/internal"
	api "deploy_template/internal/apiClient"
)

// #region agent log
func debugLogMR(hypothesisId, location, message string, data map[string]interface{}) {
	entry := map[string]interface{}{
		"sessionId":    "d2c4db",
		"hypothesisId": hypothesisId,
		"location":     location,
		"message":      message,
		"data":         data,
		"timestamp":    time.Now().UnixMilli(),
	}
	line, err := json.Marshal(entry)
	if err != nil {
		return
	}
	f, err := os.OpenFile("/home/castieltong/dev/projects/deploy/deploy_cli_deployment/.cursor/debug-d2c4db.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

// #endregion

type MR struct {
	Status                                *string `json:"status"`
	ProjectID                             *int    `json:"project_id"`
	ModelName                             *string `json:"model_name"`
	ModelVersion                          *string `json:"model_version"`
	ModelCalculationType                  *string `json:"model_calculation_type"`
	ModelDescription                      *string `json:"model_description"`
	ModelInsightsFormat                   *string `json:"model_insights_format"`
	InsightsBizType                       *string `json:"insights_biz_type"`
	RequiresDataPreparationPhase          *bool   `json:"requires_data_preparation_phase"`
	RequiresModelTrainingPhase            *bool   `json:"requires_model_training_phase"`
	RequiresBatchInsightsCalculationPhase *bool   `json:"requires_batch_insights_calculation_phase"`
	RequiresInsightsConversion            *bool   `json:"requires_insights_conversion"`
	UseMLflow                             *bool   `json:"use_mlflow"`

	DataPreparationGitRepo *string `json:"data_preparation_model_source_code_git_repo"`
	DataPreparationGitTag  *string `json:"data_preparation_model_source_code_git_tag_name"`
	DataPreparationLang    *string `json:"data_preparation_model_source_code_lang"`
	DataPreparationMain    *string `json:"data_preparation_model_source_code_main_module_or_class_name"`

	ModelTrainingGitRepo *string `json:"model_training_model_source_code_git_repo"`
	ModelTrainingGitTag  *string `json:"model_training_model_source_code_git_tag_name"`
	ModelTrainingLang    *string `json:"model_training_model_source_code_lang"`
	ModelTrainingMain    *string `json:"model_training_model_source_code_main_module_or_class_name"`

	InsightsCalcGitRepo *string `json:"insights_calc_model_source_code_git_repo"`
	InsightsCalcGitTag  *string `json:"insights_calc_model_source_code_git_tag_name"`
	InsightsCalcLang    *string `json:"insights_calc_model_source_code_lang"`
	InsightsCalcMain    *string `json:"insights_calc_model_source_code_main_module_or_class_name"`

	RealTimeAPIsGitRepo *string `json:"real_time_apis_model_source_code_git_repo"`
	RealTimeAPIsGitTag  *string `json:"real_time_apis_model_source_code_git_tag_name"`
	RealTimeAPIsLang    *string `json:"real_time_apis_model_source_code_lang"`
	RealTimeAPIsMain    *string `json:"real_time_apis_model_source_code_main_module_or_class_name"`

	InsightsTableName *string `json:"insights_table_name"`

	AzureTemplateIDForDataPreparation *int `json:"azure_template_id_for_data_preparation"`
	AzureTemplateIDForModelTraining   *int `json:"azure_template_id_for_model_training"`
	AzureTemplateIDForInsightsCalc    *int `json:"azure_template_id_for_insights_calc"`
	AzureTemplateIDForRealTimeAPIs    *int `json:"azure_template_id_for_real_time_apis"`

	DeploymentPurpose *string `json:"deployment_purpose"`
}

func LoadMrBody(dir string, env string, task string, region string) (*MR, error) {

	// Read the json file
	filepath := fmt.Sprintf("%s/config/%s/mr_%s_%s.json", dir, env, task, region)
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("error reading json file: %w", err)
	}

	var mrConfig MR
	if err := json.Unmarshal(data, &mrConfig); err != nil {
		return nil, fmt.Errorf("error unmarshalling json: %w", err)
	}

	return &mrConfig, nil
}

func mrParamsForTask(config cfg.Config, task string) cfg.MrParams {
	if task == "schedule" {
		return config.Mr.Schedule
	}
	if task == "engine" {
		return config.Mr.Engine
	}
	return config.Mr.General
}

// applyMrParams overlays non-empty YAML mr.* values onto the JSON template body.
func applyMrParams(mr *MR, params cfg.MrParams) {
	if params.ModelVersion != nil && *params.ModelVersion != "" {
		tmp := *params.ModelVersion
		mr.ModelVersion = &tmp
	}
	if params.ModelDescription != nil && *params.ModelDescription != "" {
		tmp := *params.ModelDescription
		mr.ModelDescription = &tmp
	}
	if params.DataPreparationGitTagName != nil && *params.DataPreparationGitTagName != "" {
		tmp := *params.DataPreparationGitTagName
		mr.DataPreparationGitTag = &tmp
	}
	if params.ModelTrainingGitTagName != nil && *params.ModelTrainingGitTagName != "" {
		tmp := *params.ModelTrainingGitTagName
		mr.ModelTrainingGitTag = &tmp
	}
	if params.InsightsCalcGitTagName != nil && *params.InsightsCalcGitTagName != "" {
		tmp := *params.InsightsCalcGitTagName
		mr.InsightsCalcGitTag = &tmp
	}
}

func CreateMr(config cfg.Config, dir string, projectEnv string, task string, region string, client *api.Client) (int, error) {
	// load mr yaml
	mr, err := LoadMrBody(dir, projectEnv, task, region)
	if err != nil {
		return 0, err
	}

	// update mr params
	applyMrParams(mr, mrParamsForTask(config, task))

	// prepare mr api call
	mrJSON, err := json.Marshal(mr)
	if err != nil {
		return 0, err
	}

	response, err := client.Do(http.MethodPost, "/model-registrations", mrJSON)
	if err != nil {
		return 0, fmt.Errorf("mr POST: %w", err)
	}

	// defer -> do the task right before the function ends
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, err
	}
	fmt.Printf("Response MR Status: %s\n", response.Status)
	fmt.Printf("Response MR Body: %s\n", string(body))

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return 0, fmt.Errorf("mr POST failed (%s): %s", response.Status, string(body))
	}

	// create entity response
	var r CreateEntityResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return 0, fmt.Errorf("decode mr response: %w", err)
	}

	return r.ID, nil
}
