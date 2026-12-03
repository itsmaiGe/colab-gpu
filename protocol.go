package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

const (
	pluginID      = "colab-gpu"
	pluginName    = "Colab GPU"
	pluginVersion = "1.0.0"
	providerID    = "colab"
	authFileName  = "colab-gpu.json"

	abiVersion    uint32 = 1
	schemaVersion uint32 = 11

	modelTypeOpenAI      = "openai"
	modelTypeOpenAIImage = "openai-image"
)

// RPC envelope and error structures matching CLIProxyAPI v8 pluginabi.

type rpcEnvelope struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Retryable  bool   `json:"retryable,omitempty"`
	HTTPStatus int    `json:"http_status,omitempty"`
}

func (e *rpcError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

type rpcLifecycleRequest struct {
	ConfigYAML    []byte `json:"config_yaml"`
	SchemaVersion uint32 `json:"schema_version"`
}

type rpcRegistration struct {
	SchemaVersion uint32          `json:"schema_version"`
	Metadata      rpcMetadata     `json:"metadata"`
	Capabilities  rpcCapabilities `json:"capabilities"`
}

type rpcMetadata struct {
	Name             string           `json:"Name"`
	Version          string           `json:"Version"`
	Author           string           `json:"Author"`
	GitHubRepository string           `json:"GitHubRepository"`
	Logo             string           `json:"Logo,omitempty"`
	ConfigFields     []rpcConfigField `json:"ConfigFields,omitempty"`
}

type rpcConfigField struct {
	Name        string   `json:"Name"`
	Type        string   `json:"Type"`
	Default     any      `json:"Default,omitempty"`
	EnumValues  []string `json:"EnumValues,omitempty"`
	Description string   `json:"Description,omitempty"`
}

type rpcCapabilities struct {
	ModelProvider         bool     `json:"model_provider"`
	AuthProvider          bool     `json:"auth_provider"`
	Executor              bool     `json:"executor"`
	ExecutorModelScope    string   `json:"executor_model_scope"`
	ExecutorInputFormats  []string `json:"executor_input_formats,omitempty"`
	ExecutorOutputFormats []string `json:"executor_output_formats,omitempty"`
	ManagementAPI         bool     `json:"management_api"`
	QuotaProvider         bool     `json:"quota_provider"`
}

type rpcAuthProviderEntry struct {
	Identifier string `json:"identifier"`
	Name       string `json:"name,omitempty"`
	Logo       string `json:"logo,omitempty"`
}

type rpcIdentifierResponse struct {
	Identifier string                 `json:"identifier"`
	Entries    []rpcAuthProviderEntry `json:"entries,omitempty"`
}

// AuthProvider / ModelProvider / QuotaProvider RPC contracts.

type rpcAuthData struct {
	Provider    string            `json:"Provider"`
	ID          string            `json:"ID"`
	FileName    string            `json:"FileName"`
	Label       string            `json:"Label"`
	Prefix      string            `json:"Prefix,omitempty"`
	Disabled    bool              `json:"Disabled,omitempty"`
	StorageJSON []byte            `json:"StorageJSON,omitempty"`
	Metadata    map[string]any    `json:"Metadata,omitempty"`
	Attributes  map[string]string `json:"Attributes,omitempty"`
}

type rpcAuthParseRequest struct {
	Provider string `json:"Provider"`
	Path     string `json:"Path"`
	FileName string `json:"FileName"`
	RawJSON  []byte `json:"RawJSON"`
}

type rpcAuthParseResponse struct {
	Handled bool        `json:"Handled"`
	Auth    rpcAuthData `json:"Auth"`
}

type rpcModelInfo struct {
	ID                        string   `json:"ID"`
	Object                    string   `json:"Object"`
	Created                   int64    `json:"Created"`
	OwnedBy                   string   `json:"OwnedBy"`
	Type                      string   `json:"Type"`
	DisplayName               string   `json:"DisplayName,omitempty"`
	Name                      string   `json:"Name,omitempty"`
	Description               string   `json:"Description,omitempty"`
	SupportedInputModalities  []string `json:"SupportedInputModalities,omitempty"`
	SupportedOutputModalities []string `json:"SupportedOutputModalities,omitempty"`
}

type rpcModelResponse struct {
	Provider string         `json:"Provider"`
	Models   []rpcModelInfo `json:"Models"`
}

type rpcAuthModelRequest struct {
	AuthID       string `json:"AuthID"`
	AuthProvider string `json:"AuthProvider"`
	StorageJSON  []byte `json:"StorageJSON"`
}

type rpcHostAuthSaveRequest struct {
	Name string          `json:"name"`
	JSON json.RawMessage `json:"json"`
}

type rpcQuotaDescribeResponse struct {
	SupportedProviders []string `json:"supported_providers,omitempty"`
	DisplayName        string   `json:"display_name,omitempty"`
	SupportsReset      bool     `json:"supports_reset,omitempty"`
}

type rpcQuotaMetric struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
	Unit   string  `json:"unit,omitempty"`
	Format string  `json:"format,omitempty"`
}

type rpcQuotaBucket struct {
	Window            string  `json:"window,omitempty"`
	RemainingFraction float64 `json:"remainingFraction"`
	Description       string  `json:"description,omitempty"`
}

type rpcQuotaGroup struct {
	DisplayName string           `json:"displayName,omitempty"`
	Buckets     []rpcQuotaBucket `json:"buckets,omitempty"`
}

type rpcQuotaFetchResponse struct {
	Summary []rpcQuotaMetric `json:"summary,omitempty"`
	Groups  []rpcQuotaGroup  `json:"groups,omitempty"`
}

type rpcQuotaResetResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// Executor RPC contracts.

type rpcExecutorRequest struct {
	AuthID          string         `json:"AuthID"`
	AuthProvider    string         `json:"AuthProvider"`
	Model           string         `json:"Model"`
	Format          string         `json:"Format"`
	Stream          bool           `json:"Stream"`
	Alt             string         `json:"Alt"`
	Headers         http.Header    `json:"Headers"`
	Query           url.Values     `json:"Query"`
	OriginalRequest []byte         `json:"OriginalRequest"`
	SourceFormat    string         `json:"SourceFormat"`
	Payload         []byte         `json:"Payload"`
	Metadata        map[string]any `json:"Metadata"`
	StreamID        string         `json:"stream_id,omitempty"`
	HostCallbackID  string         `json:"host_callback_id,omitempty"`
}

type rpcUsageAttribution struct {
	AuthType string `json:"auth_type,omitempty"`
	Source   string `json:"source,omitempty"`
}

type rpcExecutorResponse struct {
	Payload     []byte               `json:"Payload"`
	Headers     http.Header          `json:"Headers,omitempty"`
	Attribution *rpcUsageAttribution `json:"attribution,omitempty"`
}

type rpcExecutorStreamChunk struct {
	Payload []byte `json:"Payload,omitempty"`
	Err     string `json:"Err,omitempty"`
}

type rpcExecutorStreamResponse struct {
	Headers     http.Header              `json:"headers,omitempty"`
	Chunks      []rpcExecutorStreamChunk `json:"chunks,omitempty"`
	Attribution *rpcUsageAttribution     `json:"attribution,omitempty"`
}

type rpcHostStreamEmitRequest struct {
	StreamID    string    `json:"stream_id"`
	Payload     []byte    `json:"payload,omitempty"`
	Error       string    `json:"error,omitempty"`
	ErrorDetail *rpcError `json:"error_detail,omitempty"`
}

type rpcHostStreamCloseRequest struct {
	StreamID    string    `json:"stream_id"`
	Error       string    `json:"error,omitempty"`
	ErrorDetail *rpcError `json:"error_detail,omitempty"`
}

type rpcHostContextWaitRequest struct {
	HostCallbackID string `json:"host_callback_id"`
	TimeoutMS      int64  `json:"timeout_ms,omitempty"`
}

type rpcHostContextWaitResponse struct {
	Done   bool   `json:"done"`
	Reason string `json:"reason,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Management API RPC contracts.

type rpcManagementRoute struct {
	Method      string `json:"Method"`
	Path        string `json:"Path"`
	Description string `json:"Description,omitempty"`
}

type rpcResourceRoute struct {
	Path        string `json:"Path"`
	Menu        string `json:"Menu,omitempty"`
	Description string `json:"Description,omitempty"`
}

type rpcManagementRegistrationResponse struct {
	Routes    []rpcManagementRoute `json:"routes,omitempty"`
	Resources []rpcResourceRoute   `json:"resources,omitempty"`
}

type rpcManagementRequest struct {
	Method  string      `json:"Method"`
	Path    string      `json:"Path"`
	Headers http.Header `json:"Headers"`
	Query   url.Values  `json:"Query"`
	Body    []byte      `json:"Body"`
}

type rpcManagementResponse struct {
	StatusCode int         `json:"StatusCode"`
	Headers    http.Header `json:"Headers,omitempty"`
	Body       []byte      `json:"Body,omitempty"`
}

// Helper for RFC3339 timestamps in JSON responses.
func formatRFC3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
