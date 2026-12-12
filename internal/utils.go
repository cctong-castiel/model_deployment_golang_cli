package internal

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v2"
)

// Define structs to match your YAML structure
// Field names must be Exported (start with a capital letter)
type Config struct {
	ProjectEnv              string                  `yaml:"project_env"`
	BaseUrl                 string                  `yaml:"base_url"`
	WebUrl                  string                  `yaml:"web_url"`
	AuthUrl                 string                  `yaml:"auth_url"`
	Login                   LoginConfig             `yaml:"login"`
	BusinessUnits           []string                `yaml:"business_units"`
	Mr                      MrConfig                `yaml:"mr"`
	Mec                     map[string]interface{}  `yaml:"mec"`
	PipelineParams          PipelineParams          `yaml:"pipeline_params"`
	SchedulesPipelineParams SchedulesPipelineParams `yaml:"schedule_params"`
}

// LoginConfig holds optional Azure AD SSO settings for deploy-cli login.
type LoginConfig struct {
	ClientID string   `yaml:"client_id"`
	TenantID string   `yaml:"tenant_id"`
	Scopes   []string `yaml:"scopes"`
}

type MrConfig struct {
	Schedule MrParams `yaml:"schedule"`
	Engine   MrParams `yaml:"engine"`
	General  MrParams `yaml:"general"`
}

type MrParams struct {
	ModelVersion              *string `yaml:"model_version"`
	ModelDescription          *string `yaml:"model_description"`
	DataPreparationGitTagName *string `yaml:"data_preparation_model_source_code_git_tag_name"`
	ModelTrainingGitTagName   *string `yaml:"model_training_model_source_code_git_tag_name"`
	InsightsCalcGitTagName    *string `yaml:"insights_calc_model_source_code_git_tag_name"`
}

// type MecConfig map[string]interface{}

// type MecParams struct {
// 	ConfigName        *string `yaml:"config_name"`
// 	ConfigDescription *string `yaml:"config_description"`
// }

type PipelineParams struct {
	RunDataPreparation     bool `yaml:"run_data_preparation"`
	RunModelTraining       bool `yaml:"run_model_training"`
	RunInsightsCalculation bool `yaml:"run_insights_calculation"`
	AutoRetries            int  `yaml:"auto_retries"`
	ModelExecutionConfigID int  `yaml:"model_execution_config_id"`
}

// ToPipelineQuery builds query-string parameters for the pipeline POST endpoint.
func (p PipelineParams) ToPipelineQuery() map[string]string {
	return map[string]string{
		"run_data_preparation":      strconv.FormatBool(p.RunDataPreparation),
		"run_model_training":        strconv.FormatBool(p.RunModelTraining),
		"run_insights_calculation":  strconv.FormatBool(p.RunInsightsCalculation),
		"auto_retries":              strconv.Itoa(p.AutoRetries),
		"model_execution_config_id": strconv.Itoa(p.ModelExecutionConfigID),
	}
}

type SchedulesPipelineParams struct {
	RunDataPreparation     bool   `yaml:"run_data_preparation"`
	RunModelTraining       bool   `yaml:"run_model_training"`
	RunInsightsCalculation bool   `yaml:"run_insights_calculation"`
	AutoRetries            int    `yaml:"auto_retries"`
	ModelExecutionConfigID int    `yaml:"model_execution_config_id"`
	CronExpression         string `yaml:"cron_expression"`
}

// ToPipelineQuery builds query-string parameters for the pipeline POST endpoint.
func (p SchedulesPipelineParams) ToSchedulesPipelineQuery() map[string]string {
	return map[string]string{
		"run_data_preparation":      strconv.FormatBool(p.RunDataPreparation),
		"run_model_training":        strconv.FormatBool(p.RunModelTraining),
		"run_insights_calculation":  strconv.FormatBool(p.RunInsightsCalculation),
		"auto_retries":              strconv.Itoa(p.AutoRetries),
		"model_execution_config_id": strconv.Itoa(p.ModelExecutionConfigID),
		"cron_expression":           p.CronExpression,
	}
}

func LoadConfig(env string, region string) Config {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting working directory: %v", err)
	}
	fmt.Printf("Current working directory: %s\n", dir)

	// 1. Read the file
	data, err := os.ReadFile(fmt.Sprintf("%s/config/%s/%s_%s_config.yaml", dir, env, env, region))
	if err != nil {
		log.Fatalf("error reading file: %v", err)
	}

	// 2. Create an instance of your struct
	var config Config

	// 3. Unmarshal (parse) the YAML into the struct
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		log.Fatalf("error unmarshaling: %v", err)
	}
	return config
}

// LoadEnv loads environment variables from a .env file
func LoadEnv() {

	// Read the .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
}
