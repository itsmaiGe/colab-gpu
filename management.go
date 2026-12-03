package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func buildManagementRegistration() rpcManagementRegistrationResponse {
	return rpcManagementRegistrationResponse{
		Routes: []rpcManagementRoute{
			{Method: http.MethodGet, Path: "colab/status", Description: "Get Colab VM state, hardware telemetry, live models, and CU balance"},
			{Method: http.MethodGet, Path: "colab/usage", Description: "Get daily Compute Units usage and per-session history"},
			{Method: http.MethodPost, Path: "colab/vm/start", Description: "Allocate a Colab GPU/CPU instance and establish SSH tunnel"},
			{Method: http.MethodPost, Path: "colab/vm/stop", Description: "Terminate the active Colab instance and release billing"},
			{Method: http.MethodPost, Path: "colab/model/start", Description: "Load or hot-switch a model server on the running Colab instance"},
			{Method: http.MethodPost, Path: "colab/model/stop", Description: "Unload the active model and free GPU VRAM while keeping the instance online"},
			{Method: http.MethodPost, Path: "colab/sync-models", Description: "Re-discover live models from /v1/models and sync with CPA"},
			{Method: http.MethodPost, Path: "colab/cleanup", Description: "Release runtimes this plugin started that are still awaiting release"},
			{Method: http.MethodPost, Path: "colab/oauth/start", Description: "Generate Google Colab OAuth PKCE authorization URL"},
			{Method: http.MethodPost, Path: "colab/oauth/exchange", Description: "Exchange Google OAuth authorization code"},
			{Method: http.MethodPost, Path: "colab/oauth/disconnect", Description: "Remove stored local Google Colab OAuth token"},
			{Method: http.MethodPost, Path: "colab/proxy", Description: "Authenticated passthrough to any HTTP path on the active Colab runtime"},
		},
		Resources: []rpcResourceRoute{
			{Path: "panel", Menu: "Colab GPU", Description: "Manage on-demand Google Colab GPU runtimes"},
		},
	}
}

func handleManagementRequest(ctx context.Context, mgr *RuntimeManager, req rpcManagementRequest) rpcManagementResponse {
	path := "/" + strings.Trim(strings.TrimSpace(req.Path), "/")
	method := strings.ToUpper(strings.TrimSpace(req.Method))

	// Browser resource route (no secrets ever embedded).
	if strings.HasSuffix(path, "/panel") {
		return rpcManagementResponse{
			StatusCode: http.StatusOK,
			Headers: http.Header{
				"Content-Type":  []string{"text/html; charset=utf-8"},
				"Cache-Control": []string{"no-store"},
			},
			Body: []byte(panelHTML),
		}
	}

	switch {
	case method == http.MethodGet && strings.HasSuffix(path, "/colab/status"):
		refresh := req.Query.Get("refresh") == "1" || strings.EqualFold(req.Query.Get("refresh"), "true")
		return jsonResp(http.StatusOK, mgr.Status(ctx, refresh))

	case method == http.MethodGet && strings.HasSuffix(path, "/colab/usage"):
		days, _ := strconv.Atoi(strings.TrimSpace(req.Query.Get("days")))
		tzRaw := strings.TrimSpace(req.Query.Get("tz"))
		tzOffset, tzErr := strconv.Atoi(tzRaw)
		return jsonResp(http.StatusOK, mgr.UsageReport(days, tzOffset, tzRaw != "" && tzErr == nil))

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/vm/start"):
		var spec VMSpec
		if len(bytes.TrimSpace(req.Body)) > 0 {
			if err := json.Unmarshal(req.Body, &spec); err != nil {
				return jsonResp(http.StatusBadRequest, map[string]any{"error": "invalid JSON: " + err.Error()})
			}
		}
		if err := mgr.StartVM(spec); err != nil {
			return jsonResp(http.StatusConflict, map[string]any{"error": err.Error()})
		}
		return jsonResp(http.StatusAccepted, map[string]any{"ok": true, "phase": phaseAssigning})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/vm/stop"):
		if err := mgr.StopVM(ctx, "manual stop"); err != nil {
			return jsonResp(http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
		return jsonResp(http.StatusOK, map[string]any{"ok": true, "phase": phaseIdle})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/model/start"):
		var spec ModelSpec
		if err := json.Unmarshal(req.Body, &spec); err != nil {
			return jsonResp(http.StatusBadRequest, map[string]any{"error": "invalid JSON: " + err.Error()})
		}
		if err := mgr.StartModel(spec); err != nil {
			return jsonResp(http.StatusConflict, map[string]any{"error": err.Error()})
		}
		return jsonResp(http.StatusAccepted, map[string]any{"ok": true, "phase": phaseLoadingModel})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/model/stop"):
		if err := mgr.StopModel(ctx); err != nil {
			return jsonResp(http.StatusConflict, map[string]any{"error": err.Error()})
		}
		return jsonResp(http.StatusOK, map[string]any{"ok": true, "phase": phaseOnline})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/sync-models"):
		models, err := mgr.SyncModels(ctx)
		if err != nil {
			return jsonResp(http.StatusBadRequest, map[string]any{"error": err.Error()})
		}
		return jsonResp(http.StatusOK, map[string]any{"ok": true, "live_models": models})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/cleanup"):
		n, err := mgr.CleanupOrphans(ctx)
		if err != nil {
			return jsonResp(http.StatusBadRequest, map[string]any{"error": err.Error()})
		}
		return jsonResp(http.StatusOK, map[string]any{"ok": true, "cleaned": n})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/oauth/start"):
		authURL, err := mgr.colab.StartOAuth()
		if err != nil {
			return jsonResp(http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
		return jsonResp(http.StatusOK, map[string]any{"url": authURL})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/oauth/exchange"):
		var payload struct {
			Code string `json:"code"`
		}
		if err := json.Unmarshal(req.Body, &payload); err != nil {
			return jsonResp(http.StatusBadRequest, map[string]any{"error": "invalid JSON"})
		}
		if err := mgr.colab.ExchangeOAuthCode(ctx, payload.Code); err != nil {
			return jsonResp(http.StatusBadRequest, map[string]any{"error": err.Error()})
		}
		mgr.SyncHostAuth()
		if len(mgr.pendingReleases()) > 0 {
			mgr.kickReaper()
		}
		return jsonResp(http.StatusOK, map[string]any{"ok": true})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/oauth/disconnect"):
		if err := mgr.colab.ClearAuth(); err != nil {
			return jsonResp(http.StatusInternalServerError, map[string]any{"error": err.Error()})
		}
		mgr.SyncHostAuth()
		return jsonResp(http.StatusOK, map[string]any{"ok": true})

	case method == http.MethodPost && strings.HasSuffix(path, "/colab/proxy"):
		return handleColabProxy(ctx, mgr, req)

	default:
		return jsonResp(http.StatusNotFound, map[string]any{"error": "route not found"})
	}
}

// handleColabProxy forwards an authenticated management request to any HTTP path on the
// active Colab VM (e.g. /v1/audio/speech, /v1/videos/generations, /prompt for ComfyUI).
func handleColabProxy(ctx context.Context, mgr *RuntimeManager, req rpcManagementRequest) rpcManagementResponse {
	httpClient, _, err := mgr.BeginInference()
	if err != nil {
		return jsonResp(http.StatusServiceUnavailable, map[string]any{"error": err.Error()})
	}
	defer mgr.EndInference()

	targetPath := strings.TrimSpace(req.Query.Get("path"))
	if targetPath == "" || !strings.HasPrefix(targetPath, "/") || strings.HasPrefix(targetPath, "//") ||
		strings.Contains(targetPath, "://") || strings.ContainsAny(targetPath, "\r\n\x00") {
		return jsonResp(http.StatusBadRequest, map[string]any{"error": "query parameter 'path' must be a valid relative path starting with '/'"})
	}
	targetMethod := strings.ToUpper(strings.TrimSpace(req.Query.Get("method")))
	if targetMethod == "" {
		targetMethod = http.MethodPost
	}
	switch targetMethod {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions:
	default:
		return jsonResp(http.StatusBadRequest, map[string]any{"error": "unsupported proxy HTTP method"})
	}

	proxyCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	upReq, err := http.NewRequestWithContext(proxyCtx, targetMethod, "http://colab.local"+targetPath, bytes.NewReader(req.Body))
	if err != nil {
		return jsonResp(http.StatusBadRequest, map[string]any{"error": err.Error()})
	}
	if ct := req.Headers.Get("Content-Type"); ct != "" {
		upReq.Header.Set("Content-Type", ct)
	}
	if acc := req.Headers.Get("Accept"); acc != "" {
		upReq.Header.Set("Accept", acc)
	}

	resp, err := httpClient.Do(upReq)
	if err != nil {
		return jsonResp(http.StatusBadGateway, map[string]any{"error": fmt.Sprintf("colab proxy error: %v", err)})
	}
	defer resp.Body.Close()

	body, err := readAllCapped(resp.Body, maxResponseBytes)
	if err != nil {
		return jsonResp(http.StatusBadGateway, map[string]any{"error": err.Error()})
	}
	hdr := make(http.Header)
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		hdr.Set("Content-Type", ct)
	}
	return rpcManagementResponse{
		StatusCode: resp.StatusCode,
		Headers:    hdr,
		Body:       body,
	}
}

func jsonResp(status int, payload any) rpcManagementResponse {
	b, _ := json.Marshal(payload)
	return rpcManagementResponse{
		StatusCode: status,
		Headers: http.Header{
			"Content-Type":  []string{"application/json; charset=utf-8"},
			"Cache-Control": []string{"no-store"},
		},
		Body: b,
	}
}
