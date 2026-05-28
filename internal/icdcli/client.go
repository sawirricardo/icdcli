package icdcli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL    = "https://id.who.int"
	defaultTokenURL   = "https://icdaccessmanagement.who.int/connect/token"
	defaultAPIVersion = "v2"
	defaultLanguage   = "en"
	defaultReleaseID  = "2026-01"
	defaultLinear     = "mms"
	tokenScope        = "icdapi_access"
)

type Config struct {
	ClientID      string
	ClientSecret  string
	BaseURL       string
	TokenURL      string
	APIVersion    string
	Language      string
	ReleaseID     string
	Linearization string
	Pretty        bool
	NoCache       bool
}

func defaultConfig() Config {
	return Config{
		ClientID:      firstEnv("WHO_ICD_CLIENT_ID", "ICD_CLIENT_ID"),
		ClientSecret:  firstEnv("WHO_ICD_CLIENT_SECRET", "ICD_CLIENT_SECRET"),
		BaseURL:       defaultBaseURL,
		TokenURL:      defaultTokenURL,
		APIVersion:    defaultAPIVersion,
		Language:      defaultLanguage,
		ReleaseID:     defaultReleaseID,
		Linearization: defaultLinear,
		Pretty:        true,
	}
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return normalizeEnvValue(value)
		}
	}
	return ""
}

func normalizeEnvValue(value string) string {
	value = strings.TrimSpace(value)
	if unquoted, err := strconv.Unquote(value); err == nil {
		return unquoted
	}
	return value
}

type Client struct {
	cfg        Config
	httpClient *http.Client
	token      string
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Get(ctx context.Context, endpoint string, query url.Values) ([]byte, *http.Response, error) {
	if err := c.ensureToken(ctx); err != nil {
		return nil, nil, err
	}

	requestURL, err := c.buildURL(endpoint, query)
	if err != nil {
		return nil, nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, nil, err
	}
	c.applyHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, resp, readErr
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, resp, apiError(resp, body)
	}
	return body, resp, nil
}

func (c *Client) ensureToken(ctx context.Context) error {
	if c.token != "" {
		return nil
	}
	if c.cfg.ClientID == "" || c.cfg.ClientSecret == "" {
		return errors.New("missing ICD API credentials: set WHO_ICD_CLIENT_ID and WHO_ICD_CLIENT_SECRET")
	}

	if !c.cfg.NoCache {
		if cached, ok := c.readCachedToken(); ok {
			c.token = cached
			return nil
		}
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("scope", tokenScope)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.cfg.ClientID, c.cfg.ClientSecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return readErr
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return apiError(resp, body)
	}

	var token tokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return fmt.Errorf("decode token response: %w", err)
	}
	if token.AccessToken == "" {
		return errors.New("token response did not include access_token")
	}

	expiresIn := time.Duration(token.ExpiresIn) * time.Second
	if expiresIn <= 0 {
		expiresIn = 55 * time.Minute
	}
	c.token = token.AccessToken

	if !c.cfg.NoCache {
		_ = c.writeCachedToken(cachedToken{
			AccessToken: c.token,
			ClientID:    c.cfg.ClientID,
			TokenURL:    c.cfg.TokenURL,
			Scope:       tokenScope,
			ExpiresAt:   time.Now().Add(expiresIn).Add(-1 * time.Minute),
		})
	}
	return nil
}

func (c *Client) applyHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("API-Version", c.cfg.APIVersion)
	req.Header.Set("Accept-Language", c.cfg.Language)
}

func (c *Client) buildURL(endpoint string, query url.Values) (string, error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return "", errors.New("empty endpoint")
	}

	var parsed *url.URL
	var err error
	if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
		parsed, err = url.Parse(endpoint)
		if err != nil {
			return "", err
		}
		if parsed.Scheme == "http" {
			parsed.Scheme = "https"
		}
	} else {
		if !strings.HasPrefix(endpoint, "/") {
			endpoint = "/" + endpoint
		}
		parsed, err = url.Parse(strings.TrimRight(c.cfg.BaseURL, "/") + endpoint)
		if err != nil {
			return "", err
		}
	}

	values := parsed.Query()
	for key, vals := range query {
		for _, value := range vals {
			values.Add(key, value)
		}
	}
	parsed.RawQuery = values.Encode()
	return parsed.String(), nil
}

func (c *Client) readCachedToken() (string, bool) {
	path, err := tokenCachePath()
	if err != nil {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	var cached cachedToken
	if err := json.Unmarshal(data, &cached); err != nil {
		return "", false
	}
	if cached.AccessToken == "" ||
		cached.ClientID != c.cfg.ClientID ||
		cached.TokenURL != c.cfg.TokenURL ||
		cached.Scope != tokenScope ||
		time.Now().After(cached.ExpiresAt) {
		return "", false
	}
	return cached.AccessToken, true
}

func (c *Client) writeCachedToken(token cachedToken) error {
	path, err := tokenCachePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func tokenCachePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "icdcli", "token.json"), nil
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

type cachedToken struct {
	AccessToken string    `json:"access_token"`
	ClientID    string    `json:"client_id"`
	TokenURL    string    `json:"token_url"`
	Scope       string    `json:"scope"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func apiError(resp *http.Response, body []byte) error {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return fmt.Errorf("icd api returned %s", resp.Status)
	}
	if len(body) > 2000 {
		body = body[:2000]
	}
	return fmt.Errorf("icd api returned %s: %s", resp.Status, string(body))
}

func entityEndpoint(cfg Config, foundation bool, icd10 bool, id string) string {
	id = strings.TrimSpace(id)
	if strings.HasPrefix(id, "http://") || strings.HasPrefix(id, "https://") {
		return id
	}
	if foundation {
		return "/icd/entity/" + url.PathEscape(id)
	}
	if icd10 {
		return "/icd/release/10/" + url.PathEscape(cfg.ReleaseID) + "/" + url.PathEscape(id)
	}
	return "/icd/release/11/" + url.PathEscape(cfg.ReleaseID) + "/" + url.PathEscape(cfg.Linearization) + "/" + url.PathEscape(id)
}

func releasesEndpoint(cfg Config, icd10 bool) string {
	if icd10 {
		return "/icd/release/10"
	}
	return "/icd/release/11/" + url.PathEscape(cfg.Linearization)
}

func linearizationEndpoint(cfg Config, suffix ...string) string {
	parts := []string{"", "icd", "release", "11", cfg.ReleaseID, cfg.Linearization}
	parts = append(parts, suffix...)
	for i := range parts {
		if parts[i] != "" {
			parts[i] = url.PathEscape(parts[i])
		}
	}
	return strings.Join(parts, "/")
}

func addBool(values url.Values, key string, value bool) {
	values.Set(key, strconv.FormatBool(value))
}
