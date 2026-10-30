package call

// CreateEntityResponse is the JSON body returned by MR/MEC create endpoints.
type CreateEntityResponse struct {
	ID int `json:"id"`
}

// TokenResponse for Azure AD
type TokenResponse struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	ExtExpiresIn int    `json:"ext_expires_in"`
	AccessToken  string `json:"access_token"`
}

// CreateInsightCalResponse is the JSON body returned by /do-insights-calculation.
type CreateInsightCalResponse struct {
	Status               string `json:"status"`
	AnonymousModelExecID int    `json:"anonymous_model_exec_id"`
	CallbackToken        string `json:"callback_token"`
}

func ErrorInsightCalResponse() *CreateInsightCalResponse {
	return &CreateInsightCalResponse{
		Status:               "",
		AnonymousModelExecID: 0,
		CallbackToken:        "",
	}
}
