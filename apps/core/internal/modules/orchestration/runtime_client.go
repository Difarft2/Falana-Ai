package orchestration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Difarft2/Falana-Ai/apps/core/internal/idgen"
)

// RuntimeError is a sanitized AI runtime error.
type RuntimeError struct {
	StatusCode int
	Code       string
	Message    string
	Retryable  bool
}

func (e *RuntimeError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return e.Message
}

// RuntimeClient is the contract between core orchestration and the AI runtime.
type RuntimeClient interface {
	Chat(ctx context.Context, req RuntimeRequest) (*RuntimeResponse, error)
	Health(ctx context.Context) error
}

// HTTPRuntimeClient calls the Python AI runtime over internal HTTP.
type HTTPRuntimeClient struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewHTTPRuntimeClient constructs the HTTP runtime client.
func NewHTTPRuntimeClient(baseURL, token string) *HTTPRuntimeClient {
	return &HTTPRuntimeClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		client:  &http.Client{},
	}
}

func (c *HTTPRuntimeClient) headers(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.token != "" {
		req.Header.Set("X-Internal-Service-Token", c.token)
	}
	req.Header.Set("X-Request-ID", req.Header.Get("X-Request-ID"))
}

// Chat sends a chat request to the runtime.
func (c *HTTPRuntimeClient) Chat(ctx context.Context, payload RuntimeRequest) (*RuntimeResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, &RuntimeError{Code: "encode_error", Message: "failed to encode runtime request"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/chat", bytes.NewReader(body))
	if err != nil {
		return nil, &RuntimeError{Code: "request_error", Message: "failed to build runtime request"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.token != "" {
		req.Header.Set("X-Internal-Service-Token", c.token)
	}
	req.Header.Set("X-Request-ID", idgen.NewUUID())
	resp, err := c.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, &RuntimeError{StatusCode: 504, Code: "timeout", Message: "AI runtime request timed out", Retryable: true}
		}
		return nil, &RuntimeError{Code: "transport_error", Message: "AI runtime is unreachable", Retryable: true}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, &RuntimeError{Code: "read_error", Message: "failed to read AI runtime response", Retryable: true}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		code := "runtime_error"
		message := fmt.Sprintf("AI runtime returned HTTP %d", resp.StatusCode)
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			code, message = "runtime_auth_failed", "AI runtime rejected the internal service token"
		case http.StatusTooManyRequests:
			code, message = "rate_limited", "AI runtime rate limit reached"
		case http.StatusUnprocessableEntity:
			code, message = "invalid_request", "AI runtime rejected the request"
		case http.StatusServiceUnavailable:
			code, message = "providers_unavailable", "AI runtime providers are unavailable"
		}
		return nil, &RuntimeError{
			StatusCode: resp.StatusCode, Code: code, Message: message,
			Retryable: resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests,
		}
	}
	var out RuntimeResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, &RuntimeError{Code: "invalid_response", Message: "AI runtime returned an invalid response", Retryable: true}
	}
	if strings.TrimSpace(out.Content) == "" {
		return nil, &RuntimeError{Code: "empty_response", Message: "AI runtime returned an empty response", Retryable: true}
	}
	return &out, nil
}

// Health checks the runtime health endpoint.
func (c *HTTPRuntimeClient) Health(ctx context.Context) error {
	healthCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(healthCtx, http.MethodGet, c.baseURL+"/healthz", nil)
	if err != nil {
		return &RuntimeError{Code: "request_error", Message: "failed to build health request"}
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return &RuntimeError{Code: "transport_error", Message: "AI runtime is unreachable"}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return &RuntimeError{StatusCode: resp.StatusCode, Code: "unhealthy", Message: "AI runtime is not healthy"}
	}
	return nil
}

func isRetryable(err error) bool {
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		return runtimeErr.Retryable
	}
	return false
}

func classifyRuntimeError(err error) (string, string) {
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		return runtimeErr.Code, runtimeErr.Message
	}
	return "runtime_error", "AI runtime request failed"
}

func safeRuntimeError(err error) string {
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		return runtimeErr.Error()
	}
	return "AI runtime request failed"
}
