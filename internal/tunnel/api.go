package tunnel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// APIClient represents the HTTP API client for managing tunnels
type APIClient struct {
	baseURL    string
	httpClient *http.Client
}

// Tunnel represents a tunnel from the API
type Tunnel struct {
	ID           string     `json:"id"`
	UserID       string     `json:"user_id"`
	LocalPort    int        `json:"local_port"`
	PublicURL    string     `json:"public_url"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	LastActivity time.Time  `json:"last_activity"`
	ExpiresAt    time.Time  `json:"expires_at"`
	Analytics    *Analytics `json:"analytics,omitempty"`
}

// Analytics represents tunnel analytics
type Analytics struct {
	RequestCount      int                    `json:"request_count"`
	BytesTransferred  int64                  `json:"bytes_transferred"`
	StatusCodes       map[int]int            `json:"status_codes"`
	Endpoints         map[string]int         `json:"endpoints"`
	ResponseTimes     []time.Duration        `json:"response_times"`
	LastRequest       time.Time              `json:"last_request"`
}

// NewAPIClient creates a new API client
func NewAPIClient(baseURL string) *APIClient {
	if baseURL == "" {
		baseURL = "https://api.syntra.dev"
	}

	// Convert WebSocket URL to HTTP URL if needed
	if baseURL[:3] == "wss" {
		baseURL = "https" + baseURL[3:]
	} else if baseURL[:2] == "ws" {
		baseURL = "http" + baseURL[2:]
	}

	return &APIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetUserTunnels retrieves all tunnels for a user
func (c *APIClient) GetUserTunnels(userID string) ([]*Tunnel, error) {
	url := fmt.Sprintf("%s/tunnel/user/%s", c.baseURL, userID)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get user tunnels: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var response struct {
		Tunnels []*Tunnel `json:"tunnels"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return response.Tunnels, nil
}

// GetTunnelStatus retrieves status for a specific tunnel
func (c *APIClient) GetTunnelStatus(tunnelID string) (*Tunnel, error) {
	url := fmt.Sprintf("%s/tunnel/%s", c.baseURL, tunnelID)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get tunnel status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var tunnel Tunnel
	if err := json.NewDecoder(resp.Body).Decode(&tunnel); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &tunnel, nil
}

// StopTunnel stops a specific tunnel
func (c *APIClient) StopTunnel(tunnelID string) error {
	url := fmt.Sprintf("%s/tunnel/%s", c.baseURL, tunnelID)
	
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to stop tunnel: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	return nil
}

// CreateTunnel creates a new tunnel
func (c *APIClient) CreateTunnel(userID string, localPort int) (*Tunnel, error) {
	url := fmt.Sprintf("%s/tunnel/create", c.baseURL)
	
	payload := map[string]interface{}{
		"user_id":    userID,
		"local_port": localPort,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create tunnel: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var tunnel Tunnel
	if err := json.NewDecoder(resp.Body).Decode(&tunnel); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &tunnel, nil
}