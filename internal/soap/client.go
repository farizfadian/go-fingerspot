package soap

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client handles SOAP HTTP communication with a Fingerspot device.
type Client struct {
	baseURL    string
	key        string
	httpClient *http.Client
}

// NewClient creates a new SOAP client for the given device.
func NewClient(host string, port int, key string, timeout time.Duration) *Client {
	return &Client{
		baseURL: fmt.Sprintf("http://%s:%d/iWsService", host, port),
		key:     key,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// Execute sends a SOAP command with the given arguments and returns the parsed response.
func (c *Client) Execute(command string, args map[string]string) (*Response, error) {
	body := BuildRequest(command, c.key, args)
	return c.send(body)
}

// ExecuteOrdered sends a SOAP command with ordered arguments.
func (c *Client) ExecuteOrdered(command string, args []Arg) (*Response, error) {
	body := BuildRequestOrdered(command, c.key, args)
	return c.send(body)
}

func (c *Client) send(body string) (*Response, error) {
	req, err := http.NewRequest("POST", c.baseURL, strings.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "text/xml")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return ParseResponse(string(respBody)), nil
}

// Ping checks if the device is reachable by attempting a connection.
func (c *Client) Ping() error {
	_, err := c.Execute("GetAttLog", map[string]string{"PIN": "0"})
	if err != nil {
		return err
	}
	return nil
}
