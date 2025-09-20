package tunnel

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Config represents tunnel configuration
type Config struct {
	ServerURL string
	UserID    string
	LocalPort int
	Auth      string
	Subdomain string
	Region    string
	Verbose   bool
}

// TunnelInfo represents tunnel information
type TunnelInfo struct {
	TunnelID     string
	PublicURL    string
	LocalPort    int
	Status       string
	CreatedAt    time.Time
	LastActivity time.Time
}

// Client represents the tunnel client
type Client struct {
	config     *Config
	conn       *websocket.Conn
	tunnelInfo *TunnelInfo
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	requestLog chan RequestLog
}

// RequestLog represents a logged HTTP request
type RequestLog struct {
	Timestamp  time.Time
	Method     string
	Path       string
	StatusCode int
	Duration   time.Duration
	Size       int64
}

// NewClient creates a new tunnel client
func NewClient(config *Config) *Client {
	ctx, cancel := context.WithCancel(context.Background())
	return &Client{
		config:     config,
		ctx:        ctx,
		cancel:     cancel,
		requestLog: make(chan RequestLog, 100),
	}
}

// Connect establishes the tunnel connection
func (c *Client) Connect() error {
	// Convert HTTP URL to WebSocket URL for connection
	wsURL := c.config.ServerURL
	if wsURL == "" {
		wsURL = "wss://api.syntra.dev"
	}

	// Add WebSocket path
	wsURL = wsURL + "/tunnel/ws?user_id=" + c.config.UserID

	// Establish WebSocket connection
	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second

	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to tunnel server: %w", err)
	}

	c.conn = conn

	// Start message handling
	c.wg.Add(2)
	go c.handleMessages()
	go c.handleLocalRequests()

	return nil
}

// GetInfo returns tunnel information
func (c *Client) GetInfo() *TunnelInfo {
	return c.tunnelInfo
}

// StartMonitoring starts request monitoring
func (c *Client) StartMonitoring() {
	go func() {
		for log := range c.requestLog {
			// Print request log in real-time
			fmt.Printf("%s %s %s %d %dms %dB\n",
				log.Timestamp.Format("15:04:05"),
				log.Method,
				log.Path,
				log.StatusCode,
				log.Duration.Milliseconds(),
				log.Size,
			)
		}
	}()
}

// Wait waits for the tunnel to close
func (c *Client) Wait() {
	c.wg.Wait()
}

// Close closes the tunnel connection
func (c *Client) Close() error {
	c.cancel()
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// handleMessages handles incoming WebSocket messages
func (c *Client) handleMessages() {
	defer c.wg.Done()
	defer c.conn.Close()

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			var msg map[string]interface{}
			if err := c.conn.ReadJSON(&msg); err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					fmt.Printf("WebSocket error: %v\n", err)
				}
				return
			}

			c.processMessage(msg)
		}
	}
}

// processMessage processes incoming messages from the server
func (c *Client) processMessage(msg map[string]interface{}) {
	msgType, ok := msg["type"].(string)
	if !ok {
		return
	}

	switch msgType {
	case "handshake":
		c.handleHandshake(msg)
	case "request":
		c.handleRequest(msg)
	case "heartbeat":
		c.handleHeartbeat(msg)
	}
}

// handleHandshake handles the initial handshake message
func (c *Client) handleHandshake(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	c.tunnelInfo = &TunnelInfo{
		TunnelID:  getString(data, "tunnel_id"),
		PublicURL: getString(data, "public_url"),
		LocalPort: c.config.LocalPort,
		Status:    getString(data, "status"),
		CreatedAt: time.Now(),
	}
}

// handleRequest handles incoming HTTP requests through the tunnel
func (c *Client) handleRequest(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	requestID, _ := msg["id"].(string)
	method := getString(data, "method")
	path := getString(data, "path")
	query := getString(data, "query")
	body := getString(data, "body")
	
	// Forward request to localhost
	localURL := fmt.Sprintf("http://localhost:%d%s", c.config.LocalPort, path)
	if query != "" {
		localURL += "?" + query
	}

	startTime := time.Now()
	
	// Create HTTP client for local requests
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	var req *http.Request
	var err error

	if body != "" {
		req, err = http.NewRequest(method, localURL, strings.NewReader(body))
	} else {
		req, err = http.NewRequest(method, localURL, nil)
	}

	if err != nil {
		c.sendErrorResponse(requestID, fmt.Sprintf("Failed to create request: %v", err))
		return
	}

	// Copy headers from tunnel message
	if headers, ok := msg["headers"].(map[string]interface{}); ok {
		for key, value := range headers {
			if strValue, ok := value.(string); ok {
				req.Header.Set(key, strValue)
			}
		}
	}

	// Make the request to localhost
	resp, err := client.Do(req)
	if err != nil {
		c.sendErrorResponse(requestID, fmt.Sprintf("Failed to forward request: %v", err))
		
		// Log failed request
		c.requestLog <- RequestLog{
			Timestamp:  time.Now(),
			Method:     method,
			Path:       path,
			StatusCode: 500,
			Duration:   time.Since(startTime),
			Size:       0,
		}
		return
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.sendErrorResponse(requestID, fmt.Sprintf("Failed to read response: %v", err))
		return
	}

	// Send response back through tunnel
	responseMsg := map[string]interface{}{
		"id":   requestID,
		"type": "response",
		"data": map[string]interface{}{
			"status_code": resp.StatusCode,
			"body":        string(responseBody),
		},
		"headers": make(map[string]string),
	}

	// Copy response headers
	for key, values := range resp.Header {
		if len(values) > 0 {
			responseMsg["headers"].(map[string]string)[key] = values[0]
		}
	}

	if err := c.conn.WriteJSON(responseMsg); err != nil {
		fmt.Printf("Failed to send response: %v\n", err)
		return
	}

	// Log successful request
	c.requestLog <- RequestLog{
		Timestamp:  time.Now(),
		Method:     method,
		Path:       path,
		StatusCode: resp.StatusCode,
		Duration:   time.Since(startTime),
		Size:       int64(len(responseBody)),
	}
}

// handleHeartbeat handles heartbeat messages
func (c *Client) handleHeartbeat(msg map[string]interface{}) {
	// Send heartbeat response
	response := map[string]interface{}{
		"type": "heartbeat",
		"data": map[string]interface{}{
			"timestamp": time.Now().Unix(),
		},
	}
	c.conn.WriteJSON(response)
}

// handleLocalRequests handles requests from the tunnel to localhost
func (c *Client) handleLocalRequests() {
	defer c.wg.Done()

	// This would implement the actual local request forwarding
	// For now, it's a placeholder that keeps the goroutine alive
	<-c.ctx.Done()
}

// sendErrorResponse sends an error response back through the tunnel
func (c *Client) sendErrorResponse(requestID, errorMsg string) {
	errorResponse := map[string]interface{}{
		"id":   requestID,
		"type": "response",
		"data": map[string]interface{}{
			"status_code": 500,
			"body":        fmt.Sprintf(`{"error": "%s"}`, errorMsg),
		},
		"headers": map[string]string{
			"Content-Type": "application/json",
		},
	}

	c.conn.WriteJSON(errorResponse)
}

// getString safely gets a string value from a map
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}