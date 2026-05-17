// Package client provides the API client for GridShare CLI.
package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Client is the API client for GridShare server.
type Client struct {
	baseURL string
	token   string
	httpClient *http.Client
}

// NewClient creates a new API client.
func NewClient(baseURL string, token string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
		httpClient: &http.Client{},
	}
}

// APIResponse represents a standard API response.
type APIResponse struct {
	Code    int                    `json:"code"`
	Data    map[string]interface{} `json:"data"`
	Message string                 `json:"message"`
}

// doRequest performs an HTTP request and returns the response data.
func (c *Client) doRequest(method, path string, body io.Reader) (map[string]interface{}, error) {
	url := c.baseURL + "/api/v1" + path

	var req *http.Request
	var err error
	req, err = http.NewRequest(method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(data, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("API error: %s", apiResp.Message)
	}

	return apiResp.Data, nil
}

// doRequestList performs an HTTP request and returns a list response.
func (c *Client) doRequestList(method, path string, body io.Reader) ([]map[string]interface{}, error) {
	data, err := c.doRequest(method, path, body)
	if err != nil {
		return nil, err
	}

	items, ok := data["items"]
	if !ok {
		return []map[string]interface{}{}, nil
	}

	itemsJSON, _ := json.Marshal(items)
	var result []map[string]interface{}
	if err := json.Unmarshal(itemsJSON, &result); err != nil {
		return nil, fmt.Errorf("failed to parse items: %w", err)
	}

	return result, nil
}

// RegisterNode registers a new node.
func (c *Client) RegisterNode(name, platform string) (map[string]interface{}, error) {
	body := strings.NewReader(fmt.Sprintf(`{"name":"%s","platform":"%s","arch":"amd64","resources":{"cpu":{"model":"unknown","cores":1,"threads":1,"frequency":0,"usage":0},"memory":{"total":0,"available":0,"used":0,"usage":0},"disk":{"total":0,"available":0,"usage":0},"network":{"download_speed":0,"upload_speed":0,"latency":0}}}`, name, platform))
	return c.doRequest("POST", "/nodes/register", body)
}

// ListNodes lists all nodes for the current user.
func (c *Client) ListNodes() ([]map[string]interface{}, error) {
	return c.doRequestList("GET", "/nodes", nil)
}

// GetNode gets a node by ID.
func (c *Client) GetNode(id string) (map[string]interface{}, error) {
	return c.doRequest("GET", "/nodes/"+id, nil)
}

// UpdateNodeStatus updates a node's status.
func (c *Client) UpdateNodeStatus(id, status string) error {
	body := strings.NewReader(fmt.Sprintf(`{"status":"%s"}`, status))
	_, err := c.doRequest("PUT", "/nodes/"+id+"/status", body)
	return err
}

// SubmitTask submits a new task.
func (c *Client) SubmitTask(task map[string]interface{}) (map[string]interface{}, error) {
	data, _ := json.Marshal(task)
	body := strings.NewReader(string(data))
	return c.doRequest("POST", "/tasks", body)
}

// ListTasks lists tasks.
func (c *Client) ListTasks(params map[string]string) ([]map[string]interface{}, error) {
	path := "/tasks"
	if len(params) > 0 {
		parts := []string{}
		for k, v := range params {
			parts = append(parts, fmt.Sprintf("%s=%s", k, v))
		}
		path += "?" + strings.Join(parts, "&")
	}
	return c.doRequestList("GET", path, nil)
}

// GetTask gets a task by ID.
func (c *Client) GetTask(id string) (map[string]interface{}, error) {
	return c.doRequest("GET", "/tasks/"+id, nil)
}

// CancelTask cancels a task.
func (c *Client) CancelTask(id string) error {
	_, err := c.doRequest("PUT", "/tasks/"+id+"/cancel", nil)
	return err
}

// GetTaskLogs gets task logs.
func (c *Client) GetTaskLogs(id string) (map[string]interface{}, error) {
	return c.doRequest("GET", "/tasks/"+id+"/logs", nil)
}

// GetPointsBalance gets the current user's points balance.
func (c *Client) GetPointsBalance() (map[string]interface{}, error) {
	// Use /auth/me to get user info, then get points
	me, err := c.doRequest("GET", "/auth/me", nil)
	if err != nil {
		return nil, err
	}

	userID, ok := me["id"].(string)
	if !ok {
		return nil, fmt.Errorf("failed to get user ID")
	}

	return c.doRequest("GET", "/users/"+userID+"/points", nil)
}

// GetPointsHistory gets the points transaction history.
func (c *Client) GetPointsHistory(page int) ([]map[string]interface{}, error) {
	me, err := c.doRequest("GET", "/auth/me", nil)
	if err != nil {
		return nil, err
	}

	userID, ok := me["id"].(string)
	if !ok {
		return nil, fmt.Errorf("failed to get user ID")
	}

	return c.doRequestList("GET", fmt.Sprintf("/users/%s/points/history?page=%d", userID, page), nil)
}
