package main

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// PluginConfig defines the YAML configuration under plugins.configs.colab-gpu.
type PluginConfig struct {
	DefaultGPU          string `yaml:"default_gpu" json:"default_gpu"`
	IdleShutdownMinutes int    `yaml:"idle_shutdown_minutes" json:"idle_shutdown_minutes"`
	StateDir            string `yaml:"state_dir" json:"state_dir"`
}

func defaultPluginConfig() PluginConfig {
	return PluginConfig{
		DefaultGPU:          "AUTO",
		IdleShutdownMinutes: 20,
		StateDir:            "/CLIProxyAPI/plugins/.colab-gpu",
	}
}

func parsePluginConfigYAML(raw []byte) PluginConfig {
	cfg := defaultPluginConfig()
	if len(raw) > 0 {
		_ = yaml.Unmarshal(raw, &cfg)
	}
	if strings.TrimSpace(cfg.StateDir) == "" {
		cfg.StateDir = defaultPluginConfig().StateDir
	}
	if strings.TrimSpace(cfg.DefaultGPU) == "" {
		cfg.DefaultGPU = "AUTO"
	}
	if cfg.IdleShutdownMinutes < 0 {
		cfg.IdleShutdownMinutes = 0
	}
	return cfg
}

// GPUSpec describes a Colab hardware accelerator target.
type GPUSpec struct {
	ID          string  `json:"id"`
	Label       string  `json:"label"`
	Variant     string  `json:"variant"`
	Accelerator string  `json:"accelerator"`
	HighMem     bool    `json:"high_mem"`
	VRAMGB      int     `json:"vram_gb"`
	EstCUHour   float64 `json:"est_cu_hour"`
}

// Ordered catalog of Colab runtime shapes.
// Note: G4, H100, and L4 only exist in a single built-in high-RAM shape on Colab;
// sending shape=hm for them causes Google /tun/m/assign to reject with HTTP 400.
var gpuCatalog = []GPUSpec{
	{ID: "AUTO", Label: "Auto (G4 → A100 → H100)", Variant: "GPU", Accelerator: "AUTO", HighMem: false},
	{ID: "G4", Label: "G4 · 96 GB (RTX PRO 6000)", Variant: "GPU", Accelerator: "G4", HighMem: false, VRAMGB: 96, EstCUHour: 7.0},
	{ID: "A100_HM", Label: "A100 High-RAM · 80 GB", Variant: "GPU", Accelerator: "A100", HighMem: true, VRAMGB: 80, EstCUHour: 6.9},
	{ID: "A100", Label: "A100 · 40–80 GB", Variant: "GPU", Accelerator: "A100", HighMem: false, VRAMGB: 40, EstCUHour: 6.9},
	{ID: "H100", Label: "H100 · 80 GB", Variant: "GPU", Accelerator: "H100", HighMem: false, VRAMGB: 80, EstCUHour: 11.7},
	{ID: "L4", Label: "L4 · 24 GB", Variant: "GPU", Accelerator: "L4", HighMem: false, VRAMGB: 24, EstCUHour: 4.8},
	{ID: "T4", Label: "T4 · 16 GB", Variant: "GPU", Accelerator: "T4", HighMem: false, VRAMGB: 16, EstCUHour: 1.9},
	{ID: "CPU", Label: "CPU · No GPU", Variant: "DEFAULT", Accelerator: "", HighMem: false, VRAMGB: 0, EstCUHour: 0.08},
}

// autoGPUOrder defines the default GPU fallback sequence when GPU == "AUTO".
var autoGPUOrder = []string{"G4", "A100_HM", "A100", "H100"}

func lookupGPUSpec(id string) (GPUSpec, bool) {
	key := strings.ToUpper(strings.TrimSpace(id))
	for _, g := range gpuCatalog {
		if g.ID == key {
			return g, true
		}
	}
	return GPUSpec{}, false
}

func resolveGPUAttempts(id string) []GPUSpec {
	key := strings.ToUpper(strings.TrimSpace(id))
	if key == "" || key == "AUTO" {
		out := make([]GPUSpec, 0, len(autoGPUOrder))
		for _, k := range autoGPUOrder {
			if spec, ok := lookupGPUSpec(k); ok {
				out = append(out, spec)
			}
		}
		return out
	}
	if spec, ok := lookupGPUSpec(key); ok {
		return []GPUSpec{spec}
	}
	return resolveGPUAttempts("AUTO")
}

func writeFileAtomic0600(dir, path string, data []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	cleanup = false
	return os.Chmod(path, 0o600)
}
