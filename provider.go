package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

// AuthProvider, ModelProvider, and QuotaProvider RPC handlers for CLIProxyAPI v8.

func handleAuthIdentifier() rpcIdentifierResponse {
	return rpcIdentifierResponse{
		Identifier: providerID,
		Entries: []rpcAuthProviderEntry{
			{
				Identifier: providerID,
				Name:       pluginName,
				Logo:       colabLogoDataURI,
			},
		},
	}
}

func handleAuthParse(raw []byte) (rpcAuthParseResponse, error) {
	var req rpcAuthParseRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return rpcAuthParseResponse{}, err
	}
	if strings.ToLower(strings.TrimSpace(req.Provider)) != providerID &&
		!strings.EqualFold(strings.TrimSpace(req.FileName), authFileName) {
		return rpcAuthParseResponse{Handled: false}, nil
	}

	var doc AuthSyncSnapshot
	_ = json.Unmarshal(req.RawJSON, &doc)
	label := strings.TrimSpace(doc.Label)
	if label == "" {
		label = "Google Colab GPU"
	}

	// Prefix is deliberately empty because ModelsForAuth returns exact "colab/<model>" IDs,
	// avoiding duplicate unprefixed + prefixed routes when force-model-prefix is false.
	return rpcAuthParseResponse{
		Handled: true,
		Auth: rpcAuthData{
			Provider:    providerID,
			ID:          authFileName,
			FileName:    authFileName,
			Label:       label,
			Prefix:      "",
			Disabled:    doc.Disabled,
			StorageJSON: req.RawJSON,
			Metadata: map[string]any{
				"type":   providerID,
				"label":  label,
				"active": doc.Active,
				"gpu":    doc.GPU,
			},
			Attributes: map[string]string{
				"source": "colab-gpu-plugin",
			},
		},
	}, nil
}

// StaticModels intentionally returns an empty slice so zero colab/* models exist when stopped.
func handleModelStatic() rpcModelResponse {
	return rpcModelResponse{
		Provider: providerID,
		Models:   []rpcModelInfo{},
	}
}

// ModelsForAuth returns ONLY models currently serving on an active Colab VM.
// When the runtime is stopped or online without a loaded model, returns an empty list so
// CPA immediately unregisters all colab/* models from /v1/models and System Info.
func handleModelForAuth(mgr *RuntimeManager, raw []byte) (rpcModelResponse, error) {
	var req rpcAuthModelRequest
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &req)
	}
	live := mgr.LiveModels()
	now := time.Now().Unix()
	models := make([]rpcModelInfo, 0, len(live))
	for _, lm := range live {
		inMod := []string{"TEXT"}
		outMod := []string{"TEXT"}
		if lm.Type == modelTypeOpenAIImage {
			inMod = []string{"TEXT", "IMAGE"}
			outMod = []string{"IMAGE"}
		}
		models = append(models, rpcModelInfo{
			ID:                        lm.PublicID,
			Object:                    "model",
			Created:                   now,
			OwnedBy:                   "google-colab",
			Type:                      lm.Type,
			DisplayName:               lm.PublicID,
			Name:                      lm.UpstreamID,
			SupportedInputModalities:  inMod,
			SupportedOutputModalities: outMod,
		})
	}
	return rpcModelResponse{
		Provider: providerID,
		Models:   models,
	}, nil
}

func handleQuotaIdentifier() rpcIdentifierResponse {
	return rpcIdentifierResponse{Identifier: providerID}
}

func handleQuotaDescribe() rpcQuotaDescribeResponse {
	return rpcQuotaDescribeResponse{
		SupportedProviders: []string{providerID},
		DisplayName:        "Google Colab GPU",
		SupportsReset:      false,
	}
}

func handleQuotaFetch(ctx context.Context, mgr *RuntimeManager) (rpcQuotaFetchResponse, error) {
	if !mgr.colab.HasAuth() {
		return rpcQuotaFetchResponse{}, nil
	}
	fetchCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	ccu, err := mgr.colab.GetCCUInfo(fetchCtx, false)
	if err != nil {
		return rpcQuotaFetchResponse{}, err
	}

	bal := ccu.CurrentBalance
	if math.IsNaN(bal) || math.IsInf(bal, 0) || bal < 0 {
		bal = 0
	}
	rate := ccu.ConsumptionRateHourly
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 {
		rate = 0
	}
	bal = math.Round(bal*100) / 100
	rate = math.Round(rate*100) / 100

	remainingFrac := 1.0
	if bal <= 0 {
		remainingFrac = 0.0
	} else if bal < 100 {
		remainingFrac = bal / 100.0
	}

	desc := fmt.Sprintf("%.2f CU available · %.2f CU/hr · %d active VM(s)", bal, rate, ccu.AssignmentsCount)
	if len(ccu.EligibleGPUs) > 0 {
		desc += " · " + strings.Join(ccu.EligibleGPUs, "/")
	}

	return rpcQuotaFetchResponse{
		Summary: []rpcQuotaMetric{
			{Key: "cu_balance", Label: "Compute Units", Value: bal, Unit: "CU", Format: "number"},
			{Key: "cu_rate", Label: "Burn Rate", Value: rate, Unit: "CU/hr", Format: "number"},
			{Key: "active_runtimes", Label: "Active VMs", Value: float64(ccu.AssignmentsCount), Format: "number"},
		},
		Groups: []rpcQuotaGroup{
			{
				DisplayName: "Google Colab Compute Units",
				Buckets: []rpcQuotaBucket{
					{
						Window:            "balance",
						RemainingFraction: remainingFrac,
						Description:       desc,
					},
				},
			},
		},
	}, nil
}
