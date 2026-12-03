package main

/*
#include <stdint.h>
#include <stdlib.h>

typedef struct {
	void* ptr;
	size_t len;
} cliproxy_buffer;

typedef int (*cliproxy_host_call_fn)(void*, const char*, const uint8_t*, size_t, cliproxy_buffer*);
typedef void (*cliproxy_host_free_fn)(void*, size_t);

typedef struct {
	uint32_t abi_version;
	void* host_ctx;
	cliproxy_host_call_fn call;
	cliproxy_host_free_fn free_buffer;
} cliproxy_host_api;

typedef int (*cliproxy_plugin_call_fn)(const char*, const uint8_t*, size_t, cliproxy_buffer*);
typedef void (*cliproxy_plugin_free_fn)(void*, size_t);
typedef void (*cliproxy_plugin_shutdown_fn)(void);

typedef struct {
	uint32_t abi_version;
	cliproxy_plugin_call_fn call;
	cliproxy_plugin_free_fn free_buffer;
	cliproxy_plugin_shutdown_fn shutdown;
} cliproxy_plugin_api;

static int invoke_host_call(const cliproxy_host_api* host, const char* method, const uint8_t* req, size_t req_len, cliproxy_buffer* resp) {
	if (host == NULL || host->call == NULL) {
		return -1;
	}
	return host->call(host->host_ctx, method, req, req_len, resp);
}

static void invoke_host_free(const cliproxy_host_api* host, void* ptr, size_t len) {
	if (host != NULL && host->free_buffer != NULL && ptr != NULL) {
		host->free_buffer(ptr, len);
	}
}

extern int cliproxyPluginCall(char*, uint8_t*, size_t, cliproxy_buffer*);
extern void cliproxyPluginFree(void*, size_t);
extern void cliproxyPluginShutdown(void);
*/
import "C"

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

var (
	hostMu  sync.RWMutex
	hostAPI C.cliproxy_host_api
	hasHost bool

	mgrMu  sync.RWMutex
	mgr    *RuntimeManager
	active atomic.Bool
)

func init() {
	active.Store(true)
}

// safeGo runs fn on its own goroutine. This plugin is loaded into the CPA host process, where
// an unrecovered panic on any goroutine would terminate the whole proxy, so every background
// task starts here and a panic is handed to onPanic instead.
func safeGo(fn func(), onPanic func(r any)) {
	go func() {
		defer func() {
			if r := recover(); r != nil && onPanic != nil {
				onPanic(r)
			}
		}()
		fn()
	}()
}

func getManager() *RuntimeManager {
	mgrMu.RLock()
	m := mgr
	mgrMu.RUnlock()
	if m != nil {
		return m
	}
	mgrMu.Lock()
	defer mgrMu.Unlock()
	if mgr == nil {
		mgr = newRuntimeManager(defaultPluginConfig(), syncAuthToHost)
	}
	return mgr
}

func hostCall(method string, payload any) ([]byte, error) {
	if !active.Load() {
		return nil, fmt.Errorf("plugin is shutting down")
	}
	hostMu.RLock()
	h := hostAPI
	ok := hasHost
	hostMu.RUnlock()
	if !ok || h.call == nil {
		return nil, fmt.Errorf("host API unavailable")
	}

	reqBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	cMethod := C.CString(method)
	defer C.free(unsafe.Pointer(cMethod))

	var reqPtr *C.uint8_t
	if len(reqBytes) > 0 {
		reqPtr = (*C.uint8_t)(unsafe.Pointer(&reqBytes[0]))
	}
	var respBuf C.cliproxy_buffer
	rc := C.invoke_host_call(&h, cMethod, reqPtr, C.size_t(len(reqBytes)), &respBuf)
	var out []byte
	if respBuf.ptr != nil {
		if respBuf.len > 0 {
			out = C.GoBytes(respBuf.ptr, C.int(respBuf.len))
		}
		C.invoke_host_free(&h, respBuf.ptr, respBuf.len)
	}
	if rc != 0 {
		return out, fmt.Errorf("host call %s failed (rc=%d)", method, int(rc))
	}
	return out, nil
}

func syncAuthToHost(snap AuthSyncSnapshot) error {
	if !active.Load() {
		return nil
	}
	raw, err := marshalAuthSync(snap)
	if err != nil {
		return err
	}
	_, err = hostCall("host.auth.save", rpcHostAuthSaveRequest{
		Name: authFileName,
		JSON: raw,
	})
	return err
}

func buildRegistration() rpcRegistration {
	return rpcRegistration{
		SchemaVersion: schemaVersion,
		Metadata: rpcMetadata{
			Name:             pluginName,
			Version:          pluginVersion,
			Author:           "colab-gpu",
			GitHubRepository: "https://github.com/colab-gpu/cpa-plugin-colab-gpu",
			Logo:             colabLogoDataURI,
			ConfigFields: []rpcConfigField{
				{
					Name:        "default_gpu",
					Type:        "enum",
					Default:     "AUTO",
					EnumValues:  []string{"AUTO", "G4", "A100_HM", "A100", "H100", "L4", "T4", "CPU"},
					Description: "Default GPU target when launching a Colab runtime",
				},
				{
					Name:        "idle_shutdown_minutes",
					Type:        "integer",
					Default:     20,
					Description: "Auto-terminate the Colab VM after N idle minutes (0 disables auto-shutdown)",
				},
				{
					Name:        "state_dir",
					Type:        "string",
					Default:     "/CLIProxyAPI/plugins/.colab-gpu",
					Description: "Directory storing Google Colab OAuth credentials (0700/0600)",
				},
			},
		},
		Capabilities: rpcCapabilities{
			AuthProvider:          true,
			ModelProvider:         true,
			Executor:              true,
			ExecutorModelScope:    "oauth",
			ExecutorInputFormats:  []string{modelTypeOpenAI, modelTypeOpenAIImage},
			ExecutorOutputFormats: []string{modelTypeOpenAI, modelTypeOpenAIImage},
			ManagementAPI:         true,
			QuotaProvider:         true,
		},
	}
}

func dispatchRPC(method string, raw []byte) ([]byte, error) {
	// plugin.register is the lifecycle start and re-activates a quiesced plugin.
	if method == "plugin.register" {
		active.Store(true)
	}
	if !active.Load() && method != "plugin.shutdown" {
		return marshalError("plugin_quiesced", "plugin is quiesced", http.StatusServiceUnavailable)
	}
	m := getManager()
	ctx := context.Background()

	switch method {
	case "plugin.register":
		var req rpcLifecycleRequest
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &req)
		}
		m.Reconfigure(parsePluginConfigYAML(req.ConfigYAML))
		// Once registration completes: sync the baseline non-secret auth state so QuotaProvider
		// works immediately, and release any runtime a previous process left behind (host
		// restart or crash) — it is recorded in the ownership ledger and still billing.
		safeGo(func() {
			select {
			case <-m.closed:
				return
			case <-time.After(1200 * time.Millisecond):
			}
			if active.Load() && m.colab.HasAuth() {
				m.SyncHostAuth()
				if len(m.pendingReleases()) > 0 {
					m.kickReaper()
				}
			}
		}, nil)
		return marshalOK(buildRegistration())

	case "plugin.reconfigure":
		var req rpcLifecycleRequest
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &req)
		}
		m.Reconfigure(parsePluginConfigYAML(req.ConfigYAML))
		return marshalOK(buildRegistration())

	case "plugin.quiesce":
		active.Store(false)
		return marshalOK(struct{}{})

	case "plugin.shutdown":
		shutdownPlugin()
		return marshalOK(struct{}{})

	// AuthProvider
	case "auth.identifier":
		return marshalOK(handleAuthIdentifier())

	case "auth.parse":
		res, err := handleAuthParse(raw)
		if err != nil {
			return marshalError("auth_parse_failed", err.Error(), http.StatusBadRequest)
		}
		return marshalOK(res)

	case "auth.login.start":
		u, err := m.colab.StartOAuth()
		if err != nil {
			return marshalError("oauth_start_failed", err.Error(), http.StatusInternalServerError)
		}
		return marshalOK(map[string]any{
			"Provider": providerID,
			"URL":      u,
			"State":    "colab-remote-pkce",
		})

	case "auth.login.poll":
		if m.colab.HasAuth() {
			return marshalOK(map[string]any{
				"Status":  "completed",
				"Message": "Connected to Google Colab",
			})
		}
		return marshalOK(map[string]any{
			"Status":  "pending",
			"Message": "Complete Google OAuth in the Colab GPU panel",
		})

	case "auth.refresh":
		return marshalError("not_implemented", "OAuth tokens refresh automatically on demand", http.StatusNotImplemented)

	// ModelProvider
	case "model.static":
		return marshalOK(handleModelStatic())

	case "model.for_auth":
		res, err := handleModelForAuth(m, raw)
		if err != nil {
			return marshalError("model_for_auth_failed", err.Error(), http.StatusInternalServerError)
		}
		return marshalOK(res)

	// QuotaProvider
	case "quota.identifier":
		return marshalOK(handleQuotaIdentifier())

	case "quota.describe":
		return marshalOK(handleQuotaDescribe())

	case "quota.fetch":
		res, err := handleQuotaFetch(ctx, m)
		if err != nil {
			return marshalError("quota_fetch_failed", err.Error(), http.StatusBadGateway)
		}
		return marshalOK(res)

	case "quota.reset":
		return marshalOK(rpcQuotaResetResponse{Success: false, Message: "Colab Compute Units cannot be reset"})

	// ProviderExecutor
	case "executor.identifier":
		return marshalOK(handleExecutorIdentifier())

	case "executor.execute":
		var req rpcExecutorRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			return marshalError("invalid_request", err.Error(), http.StatusBadRequest)
		}
		res, rpcErr := executeNonStream(ctx, m, req)
		if rpcErr != nil {
			return marshalRPCError(rpcErr)
		}
		return marshalOK(res)

	case "executor.execute_stream":
		var req rpcExecutorRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			return marshalError("invalid_request", err.Error(), http.StatusBadRequest)
		}
		res, rpcErr := executeStream(ctx, m, req)
		if rpcErr != nil {
			return marshalRPCError(rpcErr)
		}
		return marshalOK(res)

	case "executor.count_tokens":
		return marshalError("not_implemented", "count_tokens is not supported by colab-gpu", http.StatusNotImplemented)

	case "executor.http_request":
		return marshalError("not_implemented", "executor.http_request is not supported", http.StatusNotImplemented)

	// ManagementAPI
	case "management.register":
		return marshalOK(buildManagementRegistration())

	case "management.handle":
		var req rpcManagementRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			return marshalError("invalid_request", err.Error(), http.StatusBadRequest)
		}
		return marshalOK(handleManagementRequest(ctx, m, req))

	default:
		return marshalError("unsupported_method", "unsupported method: "+method, http.StatusNotImplemented)
	}
}

// safeDispatch is the single entry point from the host: a panic anywhere in a handler becomes
// an internal_error response instead of crossing the C boundary and killing the host process.
func safeDispatch(method string, raw []byte) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("plugin panic in %s: %v", method, r)
		}
	}()
	return dispatchRPC(method, raw)
}

func marshalOK(v any) ([]byte, error) {
	res, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return json.Marshal(rpcEnvelope{OK: true, Result: res})
}

func marshalError(code, msg string, status int) ([]byte, error) {
	return marshalRPCError(&rpcError{Code: code, Message: msg, HTTPStatus: status})
}

func marshalRPCError(e *rpcError) ([]byte, error) {
	return json.Marshal(rpcEnvelope{OK: false, Error: e})
}

// shutdownPlugin stops serving, releases the Colab VM, and retires the manager so a later
// cliproxy_plugin_init in the same process starts from a clean one.
func shutdownPlugin() {
	active.Store(false)
	mgrMu.Lock()
	m := mgr
	mgr = nil
	mgrMu.Unlock()
	if m != nil {
		m.Shutdown()
	}
}

//export cliproxy_plugin_init
func cliproxy_plugin_init(host *C.cliproxy_host_api, out *C.cliproxy_plugin_api) (ret C.int) {
	defer func() {
		if recover() != nil {
			ret = -1
		}
	}()
	if out == nil {
		return -1
	}
	// (Re)activate: the host may quiesce or shut the plugin down and initialize it again
	// without restarting the process.
	active.Store(true)
	if host != nil {
		hostMu.Lock()
		hostAPI = *host
		hasHost = true
		hostMu.Unlock()
	}
	out.abi_version = C.uint32_t(abiVersion)
	out.call = C.cliproxy_plugin_call_fn(C.cliproxyPluginCall)
	out.free_buffer = C.cliproxy_plugin_free_fn(C.cliproxyPluginFree)
	out.shutdown = C.cliproxy_plugin_shutdown_fn(C.cliproxyPluginShutdown)
	return 0
}

//export cliproxyPluginCall
func cliproxyPluginCall(method *C.char, req *C.uint8_t, reqLen C.size_t, resp *C.cliproxy_buffer) (ret C.int) {
	defer func() {
		if recover() != nil {
			ret = -1
		}
	}()
	if method == nil || resp == nil {
		return -1
	}
	resp.ptr = nil
	resp.len = 0
	var payload []byte
	if req != nil && reqLen > 0 {
		payload = C.GoBytes(unsafe.Pointer(req), C.int(reqLen))
	}
	out, err := safeDispatch(C.GoString(method), payload)
	if err != nil {
		out, _ = marshalError("internal_error", err.Error(), http.StatusInternalServerError)
	}
	if len(out) > 0 {
		ptr := C.CBytes(out)
		resp.ptr = ptr
		resp.len = C.size_t(len(out))
	}
	return 0
}

//export cliproxyPluginFree
func cliproxyPluginFree(ptr unsafe.Pointer, _ C.size_t) {
	if ptr != nil {
		C.free(ptr)
	}
}

//export cliproxyPluginShutdown
func cliproxyPluginShutdown() {
	defer func() { _ = recover() }()
	shutdownPlugin()
	hostMu.Lock()
	hasHost = false
	hostAPI = C.cliproxy_host_api{}
	hostMu.Unlock()
}

func main() {}
