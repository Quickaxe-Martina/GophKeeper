package client

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Quickaxe-Martina/GophKeeper/internal/server/model"
)

// Client represents the GophKeeper client
type Client struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewClient creates a new client instance
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

// Register registers a new user
func (c *Client) Register(ctx context.Context, username, password string) error {
	req := model.RegisterRequest{
		Username: username,
		Password: password,
	}

	body, _ := json.Marshal(req)
	respBody, statusCode, err := c.doRequest(ctx, http.MethodPost, "/api/auth/register", body, false)
	if err != nil {
		return err
	}

	if statusCode != http.StatusCreated {
		return fmt.Errorf("registration failed: status %d - %s", statusCode, string(respBody))
	}

	return nil
}

// Login authenticates the user
func (c *Client) Login(ctx context.Context, username, password string) error {
	req := model.LoginRequest{
		Username: username,
		Password: password,
	}

	body, _ := json.Marshal(req)
	respBody, statusCode, err := c.doRequest(ctx, http.MethodPost, "/api/auth/login", body, false)
	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return fmt.Errorf("login failed: status %d - %s", statusCode, string(respBody))
	}

	var authResp model.AuthResponse
	if err := json.Unmarshal(respBody, &authResp); err != nil {
		return fmt.Errorf("failed to decode response: %w (body: %s)", err, string(respBody))
	}

	c.token = authResp.Token
	return nil
}

// CreateData creates new data item
func (c *Client) CreateData(ctx context.Context, req model.CreateDataRequest) error {
	body, _ := json.Marshal(req)
	respBody, statusCode, err := c.doRequest(ctx, http.MethodPost, "/api/data", body, true)
	if err != nil {
		return err
	}

	if statusCode != http.StatusCreated {
		return fmt.Errorf("create failed: status %d - %s", statusCode, string(respBody))
	}

	return nil
}

// ListData lists all data items
func (c *Client) ListData(ctx context.Context) ([]model.DataResponse, error) {
	respBody, statusCode, err := c.doRequest(ctx, http.MethodGet, "/api/data", nil, true)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("list failed: status %d - %s", statusCode, string(respBody))
	}

	var items []model.DataResponse
	if err := json.Unmarshal(respBody, &items); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return items, nil
}

// GetData retrieves a specific data item
func (c *Client) GetData(ctx context.Context, id string) (model.DataResponse, error) {
	respBody, statusCode, err := c.doRequest(ctx, http.MethodGet, "/api/data/"+id, nil, true)
	if err != nil {
		return model.DataResponse{}, err
	}

	if statusCode != http.StatusOK {
		return model.DataResponse{}, fmt.Errorf("get failed: status %d - %s", statusCode, string(respBody))
	}

	var item model.DataResponse
	if err := json.Unmarshal(respBody, &item); err != nil {
		return model.DataResponse{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return item, nil
}

// UpdateData updates a data item
func (c *Client) UpdateData(ctx context.Context, id string, req model.UpdateDataRequest) error {
	body, _ := json.Marshal(req)
	respBody, statusCode, err := c.doRequest(ctx, http.MethodPut, "/api/data/"+id, body, true)
	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return fmt.Errorf("update failed: status %d - %s", statusCode, string(respBody))
	}

	return nil
}

// DeleteData deletes a data item
func (c *Client) DeleteData(ctx context.Context, id string) error {
	respBody, statusCode, err := c.doRequest(ctx, http.MethodDelete, "/api/data/"+id, nil, true)
	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return fmt.Errorf("delete failed: status %d - %s", statusCode, string(respBody))
	}

	return nil
}

// Sync synchronizes data with server
func (c *Client) Sync(ctx context.Context) error {
	// TODO
	return nil
}

// doRequest executes HTTP request and returns raw body, status code and error
func (c *Client) doRequest(ctx context.Context, method, path string, body []byte, useAuth bool) ([]byte, int, error) {
	url := c.baseURL + path
	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("Content-Type", "application/json")

	if useAuth && c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("read body error: %w", err)
	}

	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		defer gr.Close()
		decoded, decErr := io.ReadAll(gr)
		if decErr == nil {
			return decoded, resp.StatusCode, nil
		}
	}

	return raw, resp.StatusCode, nil
}
