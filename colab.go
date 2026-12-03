package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	// Official Google colab-cli public desktop OAuth client (googlecolab/google-colab-cli).
	colabOAuthClientID     = "764086051850-6qr4p6gpi6hn506pt8ejuq83di341hur.apps.googleusercontent.com"
	colabOAuthClientSecret = "d-FL95Q19q7MQmFpd7hHD0Ty"
	colabOAuthAuthURI      = "https://accounts.google.com/o/oauth2/auth"
	colabOAuthTokenURI     = "https://oauth2.googleapis.com/token"
	colabRemoteRedirectURI = "https://sdk.cloud.google.com/applicationdefaultauthcode.html"

	colabDomain = "https://colab.research.google.com"
	xssiPrefix  = ")]}'\n"
)

var colabOAuthScopes = []string{
	"openid",
	"https://www.googleapis.com/auth/userinfo.profile",
	"https://www.googleapis.com/auth/userinfo.email",
	"https://www.googleapis.com/auth/cloud-platform",
	"https://www.googleapis.com/auth/colaboratory",
	"https://www.googleapis.com/auth/drive.file",
}

// OAuthToken holds the persisted Google Colab OAuth2 credentials (stored 0600 in stateDir/oauth.json).
type OAuthToken struct {
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	ExpiresIn    int     `json:"expires_in"`
	Scope        string  `json:"scope,omitempty"`
	TokenType    string  `json:"token_type,omitempty"`
	ObtainedAt   float64 `json:"obtained_at"`
}

// CCUInfo mirrors Colab's /tun/m/ccu-info response.
type CCUInfo struct {
	CurrentBalance        float64  `json:"currentBalance"`
	ConsumptionRateHourly float64  `json:"consumptionRateHourly"`
	AssignmentsCount      int      `json:"assignmentsCount"`
	EligibleGPUs          []string `json:"eligibleGpus"`
	EligibleTPUs          []string `json:"eligibleTpus"`
}

// RuntimeProxyInfo holds the per-assignment Colab runtime proxy endpoint and short-lived token.
type RuntimeProxyInfo struct {
	Token                 string `json:"token"`
	TokenExpiresInSeconds int    `json:"tokenExpiresInSeconds"`
	URL                   string `json:"url"`
}

// ListedAssignment mirrors an item in /tun/m/assignments.
type ListedAssignment struct {
	Accelerator      string           `json:"accelerator"`
	Endpoint         string           `json:"endpoint"`
	Variant          int              `json:"variant"`
	MachineShape     int              `json:"machineShape"`
	RuntimeProxyInfo RuntimeProxyInfo `json:"runtimeProxyInfo"`
}

type assignResult struct {
	Accelerator      string           `json:"accelerator"`
	Endpoint         string           `json:"endpoint"`
	RuntimeProxyInfo RuntimeProxyInfo `json:"runtimeProxyInfo"`
	Variant          any              `json:"variant"`
	MachineShape     int              `json:"machineShape"`
}

type pendingOAuth struct {
	Verifier  string
	CreatedAt time.Time
}

// ColabClient communicates with Google OAuth2 and Colab's Tunnel API (/tun/m/*).
type ColabClient struct {
	mu           sync.Mutex
	refreshMu    sync.Mutex
	stateDir     string
	token        *OAuthToken
	pending      *pendingOAuth
	httpClient   *http.Client
	oauthBaseURL string
	colabBaseURL string
	warn         func(format string, args ...any) // optional sink for non-fatal problems

	ccuMu     sync.Mutex
	cachedCCU *CCUInfo
	cachedAt  time.Time
}

func newColabClient(stateDir string) *ColabClient {
	c := &ColabClient{
		stateDir:     stateDir,
		httpClient:   &http.Client{Timeout: 65 * time.Second},
		oauthBaseURL: colabOAuthTokenURI,
		colabBaseURL: colabDomain,
	}
	_ = c.loadTokenLocked()
	return c
}

func (c *ColabClient) SetStateDir(dir string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if dir != "" && dir != c.stateDir {
		c.stateDir = dir
		c.token = nil
		_ = c.loadTokenLocked()
	}
}

func (c *ColabClient) tokenPathLocked() string {
	return filepath.Join(c.stateDir, "oauth.json")
}

func (c *ColabClient) loadTokenLocked() error {
	raw, err := os.ReadFile(c.tokenPathLocked())
	if err != nil {
		return err
	}
	var tok OAuthToken
	if err := json.Unmarshal(raw, &tok); err != nil {
		return err
	}
	if tok.RefreshToken == "" && tok.AccessToken == "" {
		return errors.New("empty oauth token")
	}
	c.token = &tok
	return nil
}

func (c *ColabClient) saveTokenLocked(tok *OAuthToken) error {
	raw, err := json.MarshalIndent(tok, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic0600(c.stateDir, c.tokenPathLocked(), raw)
}

func (c *ColabClient) HasAuth() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == nil {
		_ = c.loadTokenLocked()
	}
	return c.token != nil && (c.token.RefreshToken != "" || c.token.AccessToken != "")
}

func (c *ColabClient) ClearAuth() error {
	c.mu.Lock()
	c.token = nil
	c.pending = nil
	path := c.tokenPathLocked()
	c.mu.Unlock()

	c.InvalidateCCUCache()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (c *ColabClient) InvalidateCCUCache() {
	c.ccuMu.Lock()
	c.cachedCCU = nil
	c.cachedAt = time.Time{}
	c.ccuMu.Unlock()
}

func (c *ColabClient) StartOAuth() (string, error) {
	verifier, err := randomURLSafe(32)
	if err != nil {
		return "", err
	}
	state, err := randomURLSafe(16)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	c.mu.Lock()
	c.pending = &pendingOAuth{Verifier: verifier, CreatedAt: time.Now()}
	c.mu.Unlock()

	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {colabOAuthClientID},
		"redirect_uri":          {colabRemoteRedirectURI},
		"scope":                 {strings.Join(colabOAuthScopes, " ")},
		"state":                 {state},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"},
		"prompt":                {"consent"},
		"token_usage":           {"remote"},
	}
	return colabOAuthAuthURI + "?" + q.Encode(), nil
}

func (c *ColabClient) ExchangeOAuthCode(ctx context.Context, code string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return errors.New("authorization code is required")
	}
	c.mu.Lock()
	pend := c.pending
	c.mu.Unlock()
	if pend == nil || time.Since(pend.CreatedAt) > 30*time.Minute {
		return errors.New("no active OAuth session; generate an authorization URL first")
	}

	var tok OAuthToken
	status, body, err := c.postTokenForm(ctx, c.oauthBaseURL, url.Values{
		"code":          {code},
		"client_id":     {colabOAuthClientID},
		"client_secret": {colabOAuthClientSecret},
		"redirect_uri":  {colabRemoteRedirectURI},
		"grant_type":    {"authorization_code"},
		"code_verifier": {pend.Verifier},
	})
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("oauth token exchange failed (HTTP %d): %s", status, cleanErrorBody(body, 200))
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return err
	}
	if tok.AccessToken == "" {
		return errors.New("oauth response missing access_token")
	}
	tok.ObtainedAt = float64(time.Now().Unix())

	c.mu.Lock()
	if tok.RefreshToken == "" && c.token != nil {
		tok.RefreshToken = c.token.RefreshToken
	}
	c.token = &tok
	c.pending = nil
	err = c.saveTokenLocked(&tok)
	c.mu.Unlock()
	c.InvalidateCCUCache()
	return err
}

// postTokenForm posts one OAuth form to Google's token endpoint and returns the raw reply.
func (c *ColabClient) postTokenForm(ctx context.Context, tokenURL string, form url.Values) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, body, nil
}

func tokenUsable(tok *OAuthToken, now float64, staleToken string) bool {
	if tok == nil || tok.AccessToken == "" {
		return false
	}
	if staleToken != "" && tok.AccessToken == staleToken {
		return false
	}
	expiresIn := float64(tok.ExpiresIn)
	if expiresIn <= 0 {
		expiresIn = 3600
	}
	return now-tok.ObtainedAt < expiresIn-150
}

// getAccessToken returns a valid Google OAuth access token. If staleToken is non-empty
// (e.g. after an HTTP 401), forces a singleflight refresh unless another goroutine already
// rotated past staleToken. Never holds c.mu during network I/O.
func (c *ColabClient) getAccessToken(ctx context.Context, staleToken string) (string, error) {
	// usable returns a still-valid token, or the refresh token and endpoint needed to renew it.
	usable := func() (tok, refreshTok, oauthURL string, err error) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.token == nil && c.loadTokenLocked() != nil {
			return "", "", "", errors.New("Google Colab OAuth not connected")
		}
		if tokenUsable(c.token, float64(time.Now().Unix()), staleToken) {
			return c.token.AccessToken, "", "", nil
		}
		return "", c.token.RefreshToken, c.oauthBaseURL, nil
	}
	if tok, _, _, err := usable(); tok != "" || err != nil {
		return tok, err
	}

	// Singleflight token refresh so concurrent callers share one OAuth refresh request.
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()
	tok, refreshTok, oauthURL, err := usable()
	if tok != "" || err != nil {
		return tok, err
	}

	if refreshTok == "" {
		return "", errors.New("OAuth refresh_token missing; reconnect Google account")
	}

	var refreshed OAuthToken
	status, body, err := c.postTokenForm(ctx, oauthURL, url.Values{
		"client_id":     {colabOAuthClientID},
		"client_secret": {colabOAuthClientSecret},
		"refresh_token": {refreshTok},
		"grant_type":    {"refresh_token"},
	})
	if err != nil {
		return "", fmt.Errorf("refresh google oauth token: %w", err)
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("refresh oauth token failed (HTTP %d): %s", status, cleanErrorBody(body, 200))
	}
	if err := json.Unmarshal(body, &refreshed); err != nil {
		return "", err
	}
	if refreshed.AccessToken == "" {
		return "", errors.New("refresh returned empty access_token")
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token == nil || c.token.RefreshToken != refreshTok {
		// Auth was cleared or replaced concurrently while refreshing.
		return refreshed.AccessToken, nil
	}
	c.token.AccessToken = refreshed.AccessToken
	if refreshed.ExpiresIn > 0 {
		c.token.ExpiresIn = refreshed.ExpiresIn
	} else {
		c.token.ExpiresIn = 3600
	}
	c.token.ObtainedAt = float64(time.Now().Unix())
	if err := c.saveTokenLocked(c.token); err != nil && c.warn != nil {
		c.warn("OAuth token save warning: %v", err)
	}
	return c.token.AccessToken, nil
}

func (c *ColabClient) doColabReq(ctx context.Context, method, path string, params url.Values, extraHeaders map[string]string) (int, []byte, error) {
	accessToken, err := c.getAccessToken(ctx, "")
	if err != nil {
		return 0, nil, err
	}
	status, body, err := c.doColabReqWithToken(ctx, accessToken, method, path, params, extraHeaders)
	if err == nil && status == http.StatusUnauthorized {
		if refreshed, rErr := c.getAccessToken(ctx, accessToken); rErr == nil && refreshed != "" && refreshed != accessToken {
			return c.doColabReqWithToken(ctx, refreshed, method, path, params, extraHeaders)
		}
	}
	return status, body, err
}

func (c *ColabClient) doColabReqWithToken(ctx context.Context, accessToken, method, path string, params url.Values, extraHeaders map[string]string) (int, []byte, error) {
	q := cloneURLValues(params)
	q.Set("authuser", "0")
	fullURL := strings.TrimRight(c.colabBaseURL, "/") + path
	if encoded := q.Encode(); encoded != "" {
		fullURL += "?" + encoded
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Colab-Client-Agent", "colab-cli")
	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, body, nil
}

func cloneCCUInfo(in *CCUInfo) *CCUInfo {
	if in == nil {
		return nil
	}
	cp := *in
	if in.EligibleGPUs != nil {
		cp.EligibleGPUs = append([]string(nil), in.EligibleGPUs...)
	}
	if in.EligibleTPUs != nil {
		cp.EligibleTPUs = append([]string(nil), in.EligibleTPUs...)
	}
	return &cp
}

// GetCCUInfo fetches Compute Units balance and active assignment counts.
// When force is false, serves a 20s in-memory cache to avoid redundant API calls.
func (c *ColabClient) GetCCUInfo(ctx context.Context, force bool) (*CCUInfo, error) {
	if !force {
		c.ccuMu.Lock()
		if c.cachedCCU != nil && time.Since(c.cachedAt) < 20*time.Second {
			cp := cloneCCUInfo(c.cachedCCU)
			c.ccuMu.Unlock()
			return cp, nil
		}
		c.ccuMu.Unlock()
	}

	var info CCUInfo
	if err := c.getJSON(ctx, "/tun/m/ccu-info", nil, "ccu-info", "ccu-info", &info); err != nil {
		return nil, err
	}

	c.ccuMu.Lock()
	c.cachedCCU = cloneCCUInfo(&info)
	c.cachedAt = time.Now()
	c.ccuMu.Unlock()
	return &info, nil
}

// ListAssignments lists all active Colab runtimes on the account.
func (c *ColabClient) ListAssignments(ctx context.Context) ([]ListedAssignment, error) {
	var out struct {
		Assignments []ListedAssignment `json:"assignments"`
	}
	err := c.getJSON(ctx, "/tun/m/assignments", nil, "assignments", "assignments", &out)
	return out.Assignments, err
}

// getJSON GETs a Colab endpoint and decodes its XSSI-prefixed JSON reply into out.
func (c *ColabClient) getJSON(ctx context.Context, path string, params url.Values, what, decodeWhat string, out any) error {
	status, body, err := c.doColabReq(ctx, http.MethodGet, path, params, nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("%s HTTP %d: %s", what, status, cleanErrorBody(body, 180))
	}
	if err := json.Unmarshal(stripXSSI(body), out); err != nil {
		return fmt.Errorf("decode %s: %w", decodeWhat, err)
	}
	return nil
}

// supportsHighMemShape reports whether Google Colab's /tun/m/assign accepts shape=hm
// for the given accelerator. G4, H100, L4, and TPUs are single-shape accelerators and
// return HTTP 400 Bad Request when shape=hm is passed.
func supportsHighMemShape(accelerator string) bool {
	switch strings.ToUpper(strings.TrimSpace(accelerator)) {
	case "A100", "T4", "", "NONE":
		return true
	default:
		return false
	}
}

// Assign allocates a Colab runtime for the requested GPUSpec.
// Performs a single reconciliation GET on uncertain 502/503/504/network errors to avoid orphan VMs.
func (c *ColabClient) Assign(ctx context.Context, spec GPUSpec) (*assignResult, error) {
	nbh, err := newNotebookHash()
	if err != nil {
		return nil, err
	}
	params := url.Values{"nbh": {nbh}}
	if spec.Variant != "" && spec.Variant != "DEFAULT" {
		params.Set("variant", spec.Variant)
	}
	if spec.Accelerator != "" && spec.Accelerator != "NONE" {
		params.Set("accelerator", spec.Accelerator)
	}
	if spec.HighMem && supportsHighMemShape(spec.Accelerator) {
		params.Set("shape", "hm")
	}

	// Step 1: GET XSRF token (or reuse existing assignment).
	var preCheck struct {
		Endpoint         string           `json:"endpoint"`
		Token            string           `json:"token"`
		Accelerator      string           `json:"accelerator"`
		RuntimeProxyInfo RuntimeProxyInfo `json:"runtimeProxyInfo"`
	}
	if err := c.getJSON(ctx, "/tun/m/assign", cloneURLValues(params), "GET assign "+spec.ID, "GET assign", &preCheck); err != nil {
		return nil, err
	}
	if preCheck.Endpoint != "" && preCheck.RuntimeProxyInfo.URL != "" {
		c.InvalidateCCUCache()
		return &assignResult{
			Accelerator:      preCheck.Accelerator,
			Endpoint:         preCheck.Endpoint,
			RuntimeProxyInfo: preCheck.RuntimeProxyInfo,
		}, nil
	}
	if preCheck.Token == "" {
		return nil, fmt.Errorf("GET assign %s returned empty XSRF token", spec.ID)
	}

	// Step 2: POST assign with XSRF token.
	status, body, postErr := c.doColabReq(ctx, http.MethodPost, "/tun/m/assign", cloneURLValues(params), map[string]string{
		"X-Goog-Colab-Token": preCheck.Token,
	})
	if postErr != nil || status == http.StatusServiceUnavailable || status == http.StatusBadGateway || status == http.StatusGatewayTimeout {
		// Always reconcile with a short independent context so a mid-flight user cancel
		// still discovers a VM Google finished provisioning and allows immediate Unassign.
		reconCtx, reconCancel := context.WithTimeout(context.Background(), 8*time.Second)
		rStatus, rBody, rErr := c.doColabReq(reconCtx, http.MethodGet, "/tun/m/assign", cloneURLValues(params), nil)
		reconCancel()
		if rErr == nil && rStatus >= 200 && rStatus < 300 {
			var recon assignResult
			if json.Unmarshal(stripXSSI(rBody), &recon) == nil && recon.Endpoint != "" && recon.RuntimeProxyInfo.URL != "" {
				c.InvalidateCCUCache()
				return &recon, nil
			}
		}
		if postErr != nil {
			return nil, fmt.Errorf("POST assign %s: %w", spec.ID, postErr)
		}
		if status == http.StatusServiceUnavailable {
			return nil, fmt.Errorf("%s unavailable (HTTP 503 — Colab GPU pool capacity exhausted)", spec.ID)
		}
		return nil, fmt.Errorf("POST assign %s HTTP %d", spec.ID, status)
	}
	if status == http.StatusPreconditionFailed {
		return nil, fmt.Errorf("%s rejected (HTTP 412 — active assignment limit reached; clean up orphans first)", spec.ID)
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("POST assign %s HTTP %d: %s", spec.ID, status, cleanErrorBody(body, 180))
	}

	var res assignResult
	if err := json.Unmarshal(stripXSSI(body), &res); err != nil {
		return nil, fmt.Errorf("decode POST assign: %w", err)
	}
	if res.Endpoint == "" || res.RuntimeProxyInfo.URL == "" {
		return nil, fmt.Errorf("POST assign %s returned incomplete proxy info", spec.ID)
	}
	c.InvalidateCCUCache()
	return &res, nil
}

// Unassign terminates a Colab runtime immediately to stop CU billing.
func (c *ColabClient) Unassign(ctx context.Context, endpoint string) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil
	}
	path := "/tun/m/unassign/" + url.PathEscape(endpoint)
	status, body, err := c.doColabReq(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return err
	}
	if status == http.StatusNotFound {
		c.InvalidateCCUCache()
		return nil
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("GET unassign %s HTTP %d: %s", endpoint, status, cleanErrorBody(body, 180))
	}
	var tokResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(stripXSSI(body), &tokResp); err != nil {
		return fmt.Errorf("decode unassign XSRF: %w", err)
	}
	status, body, err = c.doColabReq(ctx, http.MethodPost, path, nil, map[string]string{
		"X-Goog-Colab-Token": tokResp.Token,
	})
	if err != nil {
		return err
	}
	c.InvalidateCCUCache()
	if status == http.StatusNotFound || (status >= 200 && status < 300) {
		return nil
	}
	return fmt.Errorf("POST unassign %s HTTP %d: %s", endpoint, status, cleanErrorBody(body, 180))
}

func stripXSSI(body []byte) []byte {
	return bytes.TrimPrefix(body, []byte(xssiPrefix))
}

func randomURLSafe(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func newNotebookHash() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	u := fmt.Sprintf("%08x_%04x_%04x_%04x_%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	return u + strings.Repeat(".", 44-len(u)), nil
}

func cloneURLValues(in url.Values) url.Values {
	out := make(url.Values, len(in))
	for k, v := range in {
		out[k] = append([]string(nil), v...)
	}
	return out
}

// truncateStr trims s to at most max bytes without splitting a multi-byte UTF-8 character.
func truncateStr(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max] + "..."
}

// cleanErrorBody extracts the <title> text when an upstream HTTP error returns an HTML page
// (such as Google's default 400/503 HTML templates), otherwise falls back to truncated text.
func cleanErrorBody(body []byte, max int) string {
	s := strings.TrimSpace(string(body))
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "<!doctype html") || strings.HasPrefix(lower, "<html") {
		if start := strings.Index(lower, "<title>"); start >= 0 {
			rest := s[start+len("<title>"):]
			if end := strings.Index(strings.ToLower(rest), "</title>"); end >= 0 {
				return truncateStr(rest[:end], max)
			}
		}
	}
	return truncateStr(s, max)
}
