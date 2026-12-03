package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	nonStreamTimeout = 15 * time.Minute
	maxResponseBytes = 64 << 20 // one buffered upstream response
)

// streamIdleTimeout bounds how long a streaming request may go without any upstream bytes
// (including the wait for response headers). A stalled engine therefore cannot hold a request
// in flight forever and keep the idle watchdog from releasing the GPU.
var (
	streamIdleTimeout   = 5 * time.Minute
	maxStreamEventBytes = 64 << 20 // one SSE event
)

var errResponseTooLarge = fmt.Errorf("upstream response exceeds %d MB", maxResponseBytes>>20)

// readAllCapped reads r fully and fails, rather than silently truncating, past max bytes.
func readAllCapped(r io.Reader, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err == nil && int64(len(b)) > max {
		return nil, errResponseTooLarge
	}
	return b, err
}

// streamEmitFn / streamCloseFn abstract CPA's host.stream.emit and host.stream.close callbacks
// (defaulting to hostCall; overridable in unit tests to verify bounded-buffer async streaming).
var (
	streamEmitFn = func(req rpcHostStreamEmitRequest) error {
		_, err := hostCall("host.stream.emit", req)
		return err
	}
	streamCloseFn = func(req rpcHostStreamCloseRequest) {
		_, _ = hostCall("host.stream.close", req)
	}
	contextWaitFn = func(req rpcHostContextWaitRequest) (rpcHostContextWaitResponse, error) {
		raw, err := hostCall("host.context.wait", req)
		if err != nil {
			return rpcHostContextWaitResponse{}, err
		}
		var env rpcEnvelope
		if json.Unmarshal(raw, &env) == nil && len(env.Result) > 0 {
			var res rpcHostContextWaitResponse
			if err := json.Unmarshal(env.Result, &res); err == nil {
				return res, nil
			}
		}
		var res rpcHostContextWaitResponse
		_ = json.Unmarshal(raw, &res)
		return res, nil
	}
)

// withHostCancel derives a request context that cancels immediately when CPA reports the
// calling HTTP client disconnected via host.context.wait. Used by every executor path.
func withHostCancel(parent context.Context, callbackID string) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	callbackID = strings.TrimSpace(callbackID)
	if callbackID == "" {
		return ctx, cancel
	}
	safeGo(func() {
		res, err := contextWaitFn(rpcHostContextWaitRequest{HostCallbackID: callbackID})
		if err == nil && res.Done && res.Reason != "closed" {
			cancel()
		}
	}, nil)
	return ctx, cancel
}

// streamGuard owns the lifetime of one upstream streaming request: it cancels the request
// when the upstream stays silent for streamIdleTimeout and records that this was the cause.
type streamGuard struct {
	cancel  context.CancelFunc
	timer   *time.Timer
	stalled atomic.Bool
}

func newStreamGuard(cancel context.CancelFunc) *streamGuard {
	g := &streamGuard{cancel: cancel}
	g.timer = time.AfterFunc(streamIdleTimeout, func() {
		g.stalled.Store(true)
		cancel()
	})
	return g
}

// progress re-arms the idle timer; call it whenever upstream bytes arrive.
func (g *streamGuard) progress() { g.timer.Reset(streamIdleTimeout) }

func (g *streamGuard) stop() {
	g.timer.Stop()
	g.cancel()
}

func handleExecutorIdentifier() rpcIdentifierResponse {
	return rpcIdentifierResponse{Identifier: providerID}
}

// resolveUpstreamTarget returns the upstream HTTP endpoint path, rewritten JSON body,
// content type, and resolved LiveModel for an ExecutorRequest.
func resolveUpstreamTarget(mgr *RuntimeManager, req rpcExecutorRequest) (string, []byte, string, LiveModel, error) {
	lm, ok := mgr.ResolveUpstreamModel(req.Model)
	if !ok {
		return "", nil, "", LiveModel{}, &rpcError{
			Code:       "model_not_found",
			Message:    fmt.Sprintf("model %q is not running on Colab", req.Model),
			HTTPStatus: http.StatusNotFound,
		}
	}

	isImage := strings.EqualFold(req.Format, modelTypeOpenAIImage) ||
		strings.EqualFold(req.SourceFormat, modelTypeOpenAIImage) ||
		lm.Type == modelTypeOpenAIImage

	contentType := "application/json"
	if ct := strings.TrimSpace(req.Headers.Get("Content-Type")); ct != "" {
		contentType = ct
	}

	body := req.Payload
	if len(body) == 0 {
		body = req.OriginalRequest
	}

	// Determine upstream path.
	path := "/v1/chat/completions"
	if isImage {
		if strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data") || isImageEditJSON(body) {
			path = "/v1/images/edits"
		} else {
			path = "/v1/images/generations"
		}
	}

	// Rewrite the "model" field to the exact upstream model ID, for JSON and form uploads alike.
	// Enforce "stream" only for chat completions so image endpoints never receive unknown keys.
	if len(body) > 0 {
		switch ct := strings.ToLower(contentType); {
		case strings.HasPrefix(ct, "application/json"):
			body = rewriteJSONModel(body, lm.UpstreamID, req.Stream, !isImage)
		case strings.HasPrefix(ct, "multipart/form-data"):
			body = rewriteMultipartModel(body, contentType, lm.UpstreamID)
		}
	}

	return path, body, contentType, lm, nil
}

func isImageEditJSON(body []byte) bool {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil {
		return false
	}
	_, hasImages := obj["images"]
	_, hasImage := obj["image"]
	return hasImages || hasImage
}

func rewriteJSONModel(raw []byte, upstreamModel string, stream, enforceStream bool) []byte {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return raw
	}
	if upstreamModel != "" {
		if enc, err := json.Marshal(upstreamModel); err == nil {
			obj["model"] = enc
		}
	}
	if enforceStream {
		if stream {
			obj["stream"] = json.RawMessage("true")
		} else {
			obj["stream"] = json.RawMessage("false")
		}
	}
	out, err := json.Marshal(obj)
	if err != nil {
		return raw
	}
	return out
}

// rewriteMultipartModel replaces the value of the "model" form field, keeping the original
// boundary and every other part byte-for-byte. Returns raw unchanged if it cannot be parsed.
func rewriteMultipartModel(raw []byte, contentType, upstreamModel string) []byte {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil || params["boundary"] == "" || upstreamModel == "" {
		return raw
	}
	var out bytes.Buffer
	mw := multipart.NewWriter(&out)
	if err := mw.SetBoundary(params["boundary"]); err != nil {
		return raw
	}
	mr := multipart.NewReader(bytes.NewReader(raw), params["boundary"])
	for {
		part, err := mr.NextRawPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return raw
		}
		w, err := mw.CreatePart(part.Header)
		if err != nil {
			return raw
		}
		if part.FormName() == "model" && part.FileName() == "" {
			_, err = io.WriteString(w, upstreamModel)
		} else {
			_, err = io.Copy(w, part)
		}
		if err != nil {
			return raw
		}
	}
	if err := mw.Close(); err != nil {
		return raw
	}
	return out.Bytes()
}

func executeNonStream(ctx context.Context, mgr *RuntimeManager, req rpcExecutorRequest) (rpcExecutorResponse, *rpcError) {
	req.Stream = false
	httpClient, _, err := mgr.BeginInference()
	if err != nil {
		return rpcExecutorResponse{}, &rpcError{
			Code:       "transient_transport",
			Message:    err.Error(),
			Retryable:  false,
			HTTPStatus: http.StatusServiceUnavailable,
		}
	}
	defer mgr.EndInference()

	path, body, contentType, lm, targetErr := resolveUpstreamTarget(mgr, req)
	if targetErr != nil {
		if re, ok := targetErr.(*rpcError); ok {
			return rpcExecutorResponse{}, re
		}
		return rpcExecutorResponse{}, &rpcError{Code: "request_scoped", Message: targetErr.Error(), HTTPStatus: http.StatusBadRequest}
	}

	reqCtx, reqCancel := withHostCancel(ctx, req.HostCallbackID)
	defer reqCancel()
	reqCtx, stopTimer := context.WithTimeout(reqCtx, nonStreamTimeout)
	defer stopTimer()

	upReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, "http://colab.local"+path, bytes.NewReader(body))
	if err != nil {
		return rpcExecutorResponse{}, &rpcError{Code: "request_scoped", Message: err.Error(), HTTPStatus: http.StatusBadRequest}
	}
	upReq.Header.Set("Content-Type", contentType)
	upReq.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(upReq)
	if err != nil {
		return rpcExecutorResponse{}, &rpcError{
			Code:       "transient_transport",
			Message:    fmt.Sprintf("upstream Colab request failed: %v", err),
			HTTPStatus: http.StatusBadGateway,
		}
	}
	defer resp.Body.Close()

	respBody, err := readAllCapped(resp.Body, maxResponseBytes)
	if err != nil {
		return rpcExecutorResponse{}, &rpcError{
			Code:       "transient_transport",
			Message:    fmt.Sprintf("read Colab response: %v", err),
			HTTPStatus: http.StatusBadGateway,
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		code := "upstream_error"
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			code = "request_scoped"
		}
		return rpcExecutorResponse{}, &rpcError{
			Code:       code,
			Message:    fmt.Sprintf("Colab server HTTP %d: %s", resp.StatusCode, cleanErrorBody(respBody, 400)),
			HTTPStatus: resp.StatusCode,
		}
	}

	return rpcExecutorResponse{
		Payload: respBody,
		Headers: copyResponseHeaders(resp.Header),
		Attribution: &rpcUsageAttribution{
			AuthType: "oauth",
			Source:   "colab:" + lm.UpstreamID,
		},
	}, nil
}

// executeStream opens the upstream SSE request, verifies 2xx headers synchronously, and when
// CPA supplies a stream_id, spawns a background goroutine to emit chunks via host.stream.emit
// and returns immediately so CPA can begin draining its bounded 16-chunk streamBridge without deadlocking.
func executeStream(ctx context.Context, mgr *RuntimeManager, req rpcExecutorRequest) (rpcExecutorStreamResponse, *rpcError) {
	req.Stream = true
	httpClient, _, err := mgr.BeginInference()
	if err != nil {
		return rpcExecutorStreamResponse{}, &rpcError{
			Code:       "transient_transport",
			Message:    err.Error(),
			HTTPStatus: http.StatusServiceUnavailable,
		}
	}
	handedOff := false
	defer func() {
		if !handedOff {
			mgr.EndInference()
		}
	}()

	path, body, contentType, lm, targetErr := resolveUpstreamTarget(mgr, req)
	if targetErr != nil {
		if re, ok := targetErr.(*rpcError); ok {
			return rpcExecutorStreamResponse{}, re
		}
		return rpcExecutorStreamResponse{}, &rpcError{Code: "request_scoped", Message: targetErr.Error(), HTTPStatus: http.StatusBadRequest}
	}

	streamID := strings.TrimSpace(req.StreamID)
	reqCtx, reqCancel := withHostCancel(ctx, req.HostCallbackID)
	guard := newStreamGuard(reqCancel)
	upReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, "http://colab.local"+path, bytes.NewReader(body))
	if err != nil {
		guard.stop()
		return rpcExecutorStreamResponse{}, &rpcError{Code: "request_scoped", Message: err.Error(), HTTPStatus: http.StatusBadRequest}
	}
	upReq.Header.Set("Content-Type", contentType)
	upReq.Header.Set("Accept", "text/event-stream")

	resp, err := httpClient.Do(upReq)
	if err != nil {
		guard.stop()
		if guard.stalled.Load() {
			err = fmt.Errorf("no response within %s", streamIdleTimeout)
		}
		return rpcExecutorStreamResponse{}, &rpcError{
			Code:       "transient_transport",
			Message:    fmt.Sprintf("upstream Colab stream failed: %v", err),
			HTTPStatus: http.StatusBadGateway,
		}
	}
	guard.progress()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		guard.stop()
		code := "upstream_error"
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			code = "request_scoped"
		}
		return rpcExecutorStreamResponse{}, &rpcError{
			Code:       code,
			Message:    fmt.Sprintf("Colab server HTTP %d: %s", resp.StatusCode, cleanErrorBody(errBody, 400)),
			HTTPStatus: resp.StatusCode,
		}
	}

	outHeaders := copyResponseHeaders(resp.Header)
	if outHeaders.Get("Content-Type") == "" {
		outHeaders.Set("Content-Type", "text/event-stream")
	}
	attr := &rpcUsageAttribution{
		AuthType: "oauth",
		Source:   "colab:" + lm.UpstreamID,
	}

	// Async streaming contract for CPA v8 streamBridge: return headers immediately and push
	// SSE frames from a background goroutine so the 16-chunk bridge buffer never deadlocks.
	if streamID != "" {
		handedOff = true
		safeGo(func() { pumpUpstreamSSE(mgr, resp.Body, guard, streamID) }, nil)
		return rpcExecutorStreamResponse{Headers: outHeaders, Attribution: attr}, nil
	}

	// Buffered fallback when no stream_id is provided (unit tests / legacy hosts).
	defer guard.stop()
	defer resp.Body.Close()
	guard.timer.Reset(nonStreamTimeout)
	all, err := readAllCapped(resp.Body, maxResponseBytes)
	if err != nil {
		return rpcExecutorStreamResponse{}, &rpcError{Code: "stream_truncated", Message: err.Error(), HTTPStatus: http.StatusBadGateway}
	}
	return rpcExecutorStreamResponse{
		Headers:     outHeaders,
		Chunks:      []rpcExecutorStreamChunk{{Payload: all}},
		Attribution: attr,
	}, nil
}

// pumpUpstreamSSE streams complete SSE events from respBody to CPA via host.stream.emit,
// cancels the upstream HTTP request immediately if the client disconnects or the upstream
// stalls, and guarantees respBody close, mgr.EndInference(), and host.stream.close on exit.
func pumpUpstreamSSE(mgr *RuntimeManager, respBody io.ReadCloser, guard *streamGuard, streamID string) {
	var endOnce sync.Once
	finish := func(closeReq rpcHostStreamCloseRequest) {
		endOnce.Do(func() {
			guard.stop()
			_ = respBody.Close()
			mgr.EndInference()
			streamCloseFn(closeReq)
		})
	}
	defer func() {
		if r := recover(); r != nil {
			finish(rpcHostStreamCloseRequest{
				StreamID: streamID,
				Error:    fmt.Sprintf("stream panic: %v", r),
			})
			return
		}
		finish(rpcHostStreamCloseRequest{StreamID: streamID})
	}()

	truncated := func(msg string) rpcHostStreamCloseRequest {
		return rpcHostStreamCloseRequest{
			StreamID:    streamID,
			Error:       msg,
			ErrorDetail: &rpcError{Code: "stream_truncated", Message: msg, HTTPStatus: http.StatusBadGateway},
		}
	}

	reader := bufio.NewReaderSize(respBody, 32*1024)
	var eventBuf bytes.Buffer
	flushEvent := func() error {
		if eventBuf.Len() == 0 {
			return nil
		}
		payload := bytes.Clone(eventBuf.Bytes())
		eventBuf.Reset()
		mgr.TouchActivity()
		return streamEmitFn(rpcHostStreamEmitRequest{
			StreamID: streamID,
			Payload:  payload,
		})
	}

	lineLen := 0
	for {
		frag, readErr := reader.ReadSlice('\n')
		if len(frag) > 0 {
			guard.progress()
			lineLen += len(frag)
			eventBuf.Write(frag)
			if eventBuf.Len() > maxStreamEventBytes {
				finish(truncated(fmt.Sprintf("upstream SSE event exceeds %d bytes", maxStreamEventBytes)))
				return
			}
		}
		if errors.Is(readErr, bufio.ErrBufferFull) {
			// Still reading a long line (>32 KiB); keep accumulating under the cap above.
			continue
		}
		if len(frag) > 0 && readErr == nil {
			// A line is an SSE event boundary only if the whole line is empty (only CR/LF).
			if lineLen == len(frag) && len(bytes.TrimRight(frag, "\r\n")) == 0 {
				if err := flushEvent(); err != nil {
					finish(rpcHostStreamCloseRequest{StreamID: streamID})
					return
				}
			}
			lineLen = 0
		}
		if readErr != nil {
			if err := flushEvent(); err != nil {
				finish(rpcHostStreamCloseRequest{StreamID: streamID})
				return
			}
			if readErr != io.EOF {
				msg := readErr.Error()
				if guard.stalled.Load() {
					msg = fmt.Sprintf("upstream produced no data for %s", streamIdleTimeout)
				}
				finish(truncated(msg))
				return
			}
			break
		}
	}
	finish(rpcHostStreamCloseRequest{StreamID: streamID})
}

func copyResponseHeaders(in http.Header) http.Header {
	out := make(http.Header)
	for _, k := range []string{"Content-Type", "X-Request-Id"} {
		if v := in.Get(k); v != "" {
			out.Set(k, v)
		}
	}
	return out
}
