package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Client is an authenticated, ledger-scoped HTTP client for the corren API.
type Client struct {
	BaseURL string
	APIKey  string
	Ledger  string
	Profile string
	http    *http.Client
}

// APIError is a typed corren API failure (carries the AAOIFI standard_ref on a
// Sharia/guard denial).
type APIError struct {
	Status      int
	Code        string
	Message     string
	StandardRef string
}

func (e *APIError) Error() string {
	if e.StandardRef != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.StandardRef)
	}
	if e.Message != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return e.Code
}

// NewClient builds a client from the active profile, with the CORREN_API_URL /
// CORREN_API_KEY environment variables as fallback (never a hardcoded URL).
func NewClient(cmd *cobra.Command) (*Client, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	name := ActiveProfileName(cmd, cfg)
	prof := cfg.Profiles[name]

	apiURL := prof.APIURL
	if apiURL == "" {
		apiURL = os.Getenv("CORREN_API_URL")
	}
	if apiURL == "" {
		return nil, fmt.Errorf("no API URL for profile %q: set CORREN_API_URL or run `corren login`", name)
	}
	apiKey := prof.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("CORREN_API_KEY")
	}
	ledger, _ := cmd.Flags().GetString(LedgerFlag)
	if ledger == "" {
		ledger = "main"
	}
	return &Client{
		BaseURL: strings.TrimRight(apiURL, "/"),
		APIKey:  apiKey,
		Ledger:  ledger,
		Profile: name,
		http:    &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// envelope is corren's standard response shape.
type envelope struct {
	Ok           bool            `json:"ok"`
	Data         json.RawMessage `json:"data"`
	Cursor       json.RawMessage `json:"cursor"`
	Error        json.RawMessage `json:"error"`
	Message      string          `json:"message"`
	ErrorMessage string          `json:"error_message"`
	StandardRef  string          `json:"standard_ref"`
}

func (c *Client) urlFor(path string, ledgerScoped bool) string {
	if ledgerScoped {
		return fmt.Sprintf("%s/%s%s", c.BaseURL, url.PathEscape(c.Ledger), path)
	}
	return c.BaseURL + path
}

// do performs a request and returns the unwrapped data/cursor payload.
func (c *Client) do(method, path string, ledgerScoped bool, body interface{}, raw []byte) (json.RawMessage, error) {
	var reader io.Reader
	if raw != nil {
		reader = bytes.NewReader(raw)
	} else if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.urlFor(path, ledgerScoped), reader)
	if err != nil {
		return nil, err
	}
	if body != nil || raw != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", c.BaseURL, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	var env envelope
	_ = json.Unmarshal(b, &env)

	if resp.StatusCode >= 400 {
		return nil, &APIError{
			Status:      resp.StatusCode,
			Code:        errorCode(env, resp.StatusCode),
			Message:     firstNonEmpty(env.Message, env.ErrorMessage),
			StandardRef: env.StandardRef,
		}
	}
	if len(env.Cursor) > 0 {
		return env.Cursor, nil
	}
	return env.Data, nil
}

// Get/Post/Delete on the ledger-scoped API.
func (c *Client) Get(path string) (json.RawMessage, error)  { return c.do(http.MethodGet, path, true, nil, nil) }
func (c *Client) Delete(path string) (json.RawMessage, error) { return c.do(http.MethodDelete, path, true, nil, nil) }
func (c *Client) Post(path string, body interface{}) (json.RawMessage, error) {
	return c.do(http.MethodPost, path, true, body, nil)
}

// ScriptResult is the response of POST /:ledger/script.
type ScriptResult struct {
	Ok  bool   `json:"ok"`
	Err string `json:"err"`
}

// RunScript posts a FaRl script (with optional typed vars) for execution.
func (c *Client) RunScript(plain string, vars map[string]json.RawMessage) (*ScriptResult, error) {
	body := map[string]interface{}{"plain": plain}
	if len(vars) > 0 {
		body["vars"] = vars
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, c.urlFor("/script", true), bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", c.BaseURL, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var r ScriptResult
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("unexpected response: %s", strings.TrimSpace(string(raw)))
	}
	return &r, nil
}

func errorCode(env envelope, status int) string {
	if len(env.Error) > 0 {
		var s string
		if json.Unmarshal(env.Error, &s) == nil && s != "" {
			return s
		}
	}
	return fmt.Sprintf("HTTP_%d", status)
}

func firstNonEmpty(xs ...string) string {
	for _, s := range xs {
		if s != "" {
			return s
		}
	}
	return ""
}
