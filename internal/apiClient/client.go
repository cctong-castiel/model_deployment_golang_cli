package apiClient

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is our custom HTTP client that wraps the standard http.Client
type Client struct {
	BaseURL    string
	Headers    map[string]string
	HttpClient *http.Client
	Params     url.Values
}

// NewClient initializes the client with default settings
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		Headers: make(map[string]string),
		Params:  url.Values{},
		HttpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SetHeader adds a persistent header to all requests (like Auth)
func (c *Client) SetHeader(key, value string) {
	c.Headers[key] = value
}

// SetParam sets a query parameter for the next request (replaces prior values for key).
func (c *Client) SetParam(key, value string) {
	c.Params.Set(key, value)
}

// SetParams replaces query parameters for the next request.
func (c *Client) SetParams(paramsMap map[string]string) {
	c.Params = url.Values{}
	for key, value := range paramsMap {
		c.Params.Set(key, value)
	}
}

// EncodeParams returns URL-encoded form body bytes from Params and clears Params
// so they are not also appended as query parameters on the next Do call.
func (c *Client) EncodeParams() []byte {
	body := []byte(c.Params.Encode())
	c.Params = url.Values{}
	return body
}

// Do handles the core logic for any HTTP method
func (c *Client) Do(method, path string, body []byte) (*http.Response, error) {
	requestURL := c.BaseURL + path
	if enc := c.Params.Encode(); enc != "" {
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		requestURL += sep + enc
	}
	c.Params = url.Values{}

	// Prepare the body buffer
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewBuffer(body)
	}

	// Create the request
	req, err := http.NewRequest(method, requestURL, bodyReader)
	if err != nil {
		return nil, err
	}

	// Apply custom persistent headers
	for k, v := range c.Headers {
		req.Header.Set(k, v)
	}

	// Ensure JSON content type for POST/PUT if not already set
	if method == http.MethodPost || method == http.MethodPut {
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}
	}

	// Call the api
	return c.HttpClient.Do(req)
}
