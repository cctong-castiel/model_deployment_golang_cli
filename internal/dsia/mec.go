package call

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	cfg "deploy_template/internal"
	api "deploy_template/internal/apiClient"
)

type MEC struct {
	Status              *string `json:"status"`
	ModelRegistrationID int     `json:"model_registration_id"`
	BusinessUnitID      *int    `json:"business_unit_id"`
	ConfigName          *string `json:"config_name"`
	ConfigDescription   *string `json:"config_description"`

	BlobWithInputData   *string `json:"blob_with_input_data"`
	InsightsSQLDBName   *string `json:"insights_sql_db_name"`
	MLflowExperimentURL *string `json:"mlflow_experiment_url"`

	SparkConfForDataPreparation     *string `json:"spark_conf_for_data_preparation"`
	SparkConfForModelTraining       *string `json:"spark_conf_for_model_training"`
	SparkConfForInsightsCalculation *string `json:"spark_conf_for_insights_calculation"`
	SparkConfForInsightsConversion  *string `json:"spark_conf_for_insights_conversion"`

	AzureTemplateParamsForDataPreparation     *string `json:"azure_template_params_for_data_preparation"`
	AzureTemplateParamsForModelTraining       *string `json:"azure_template_params_for_model_training"`
	AzureTemplateParamsForInsightsCalculation *string `json:"azure_template_params_for_insights_calculation"`
	AzureTemplateParamsForInsightsConversion  *string `json:"azure_template_params_for_insights_conversion"`

	ModelParameters []interface{} `json:"model_parameters"`
	APIDependencies []interface{} `json:"api_dependencies"`

	MaxExecutionDuration MaxExecutionDuration `json:"max_execution_duration"`

	Secrets           []interface{} `json:"secrets"`
	DeploymentPurpose *string       `json:"deployment_purpose"`
}

type MaxExecutionDuration struct {
	ModelTrainingMaxHours       *int `json:"model_training_max_hours"`
	DataPreparationMaxHours     *int `json:"data_preparation_max_hours"`
	InsightsCalculationMaxHours *int `json:"insights_calculation_max_hours"`
	InsightsConversionMaxHours  *int `json:"insights_conversion_max_hours"`
}

func LoadMecBody(dir string, env string, bu string) (*MEC, error) {

	// Read the json file
	filepath := fmt.Sprintf("%s/config/%s/mec_POST_%s.json", dir, env, bu)
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("error reading json file: %w", err)
	}

	var mecConfig MEC
	if err := json.Unmarshal(data, &mecConfig); err != nil {
		return nil, fmt.Errorf("error unmarshalling json: %w", err)
	}

	return &mecConfig, nil
}

func mecParamsForTask(config cfg.Config, bu string) map[interface{}]interface{} {
	fmt.Println("Processing mecParamsForTask")
	// fmt.Println(config.Mec[bu])
	// fmt.Printf("%T\n", config.Mec[bu])
	if mecParams, ok := config.Mec[bu].(map[interface{}]interface{}); ok {
		fmt.Printf("Loading the Mec from config yaml file for %s\n", bu)
		return mecParams
	}
	return nil
}

func applyMecParams(mec *MEC, params map[interface{}]interface{}) {
	fmt.Print("Processing applyMecParams\n")

	// type assertion already check if params["config_name"] is nil
	fmt.Print("Updating mec config_name")
	if v, ok := params["config_name"].(string); ok && v != "" {
		mec.ConfigName = &v
	}

	// type assertion alread check if params["config_description"] is nil
	fmt.Print("Updating mec config_description\n")
	if v, ok := params["config_description"].(string); ok && v != "" {
		mec.ConfigDescription = &v
	}
}

func CreateMec(config cfg.Config, dir string, projectEnv string, bu string, client *api.Client, mrId *int) (int, error) {
	// load mec yaml
	mec, err := LoadMecBody(dir, projectEnv, bu)
	if err != nil {
		return 0, err
	}

	// update mec params
	updateMec := mecParamsForTask(config, bu)
	if updateMec != nil {
		applyMecParams(mec, updateMec)
	}

	// check if need to update mrId
	fmt.Printf("MR in CreateMec: %+v\n", *mrId)
	if mrId != nil {
		mec.ModelRegistrationID = *mrId
		fmt.Printf("MR != nil in CreateMec: %+v\n", mec.ModelRegistrationID)
	}

	// prepare mec api call
	mecJSON, err := json.Marshal(mec)
	if err != nil {
		return 0, err
	}
	response, err := client.Do(http.MethodPost, "/model-execution-configs", mecJSON)
	if err != nil {
		return 0, fmt.Errorf("mec POST: %w", err)
	}

	// defer -> do the task right before the function ends
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, err
	}
	fmt.Printf("Response MEC Status: %s\n", response.Status)
	// fmt.Printf("MEC in CreateMec: %+v\n", mec)
	// fmt.Printf("Body in CreateMec: %+v\n", string(body))

	// create entity response
	var r CreateEntityResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return 0, fmt.Errorf("decode mec response: %w", err)
	}

	return r.ID, nil
}
