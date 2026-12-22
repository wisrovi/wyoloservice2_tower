package state

import (
	"fmt"
	"strings"
)

type errorRule struct {
	category string
	label    string
	keywords []string
}

var errorRules = []errorRule{
	{
		category: ErrCatVRAM,
		label:    "Sobrecarga (VRAM)",
		keywords: []string{"out of memory", "cuda error", "oom", "cublas", "alloc", "memoryerror"},
	},
	{
		category: ErrCatData,
		label:    "Cristales rotos (Datos)",
		keywords: []string{"dataset", "no labels", "images found", "corrupt", "file not found", "no such file", "filenotfounderror", "empty dataset"},
	},
	{
		category: ErrCatNaN,
		label:    "Estructura (NaN)",
		keywords: []string{"nan", "inf", "diverg", "loss became", "gradient overflow"},
	},
	{
		category: ErrCatTimeout,
		label:    "Obra Precintada",
		keywords: []string{"revoked", "timeout", "timed out", "cancelled", "canceled", "sigterm", "sigkill"},
	},
	{
		category: ErrCatConfig,
		label:    "Error de Planos",
		keywords: []string{"yaml", "keyerror", "valueerror", "shape", "validation", "invalid config", "schema"},
	},
}

// ClassifyError maps a raw technical error string into a construction-metaphor
// category and a concise human-readable floor sign label.
func ClassifyError(msg string) (string, string) {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return ErrCatGeneric, "Error de Obra"
	}
	for _, r := range errorRules {
		for _, kw := range r.keywords {
			if strings.Contains(lower, kw) {
				return r.category, r.label
			}
		}
	}
	return ErrCatGeneric, "Error de Obra"
}

// ErrorBannerLabel returns the short construction sign label for an error category.
func ErrorBannerLabel(category string) string {
	for _, r := range errorRules {
		if r.category == category {
			return r.label
		}
	}
	return "Error de Obra"
}

// ExtractErrorMessage normalizes StudyResponse.ErrorData into a single concise line.
func ExtractErrorMessage(errData any) string {
	if errData == nil {
		return ""
	}
	var raw string
	switch v := errData.(type) {
	case string:
		raw = v
	case map[string]any:
		for _, k := range []string{"error", "message", "detail", "exc_message", "traceback"} {
			if s, ok := v[k].(string); ok && strings.TrimSpace(s) != "" {
				raw = s
				break
			}
		}
		if raw == "" {
			raw = fmt.Sprintf("%v", v)
		}
	default:
		raw = fmt.Sprintf("%v", v)
	}
	raw = strings.TrimSpace(raw)
	if idx := strings.IndexByte(raw, '\n'); idx >= 0 {
		raw = strings.TrimSpace(raw[:idx])
	}
	if len(raw) > 140 {
		raw = raw[:137] + "..."
	}
	return raw
}

// MetricLabelForTask returns a concise metric label for floor badges.
func MetricLabelForTask(task, fitness string) string {
	f := strings.ToLower(fitness)
	switch {
	case strings.Contains(f, "50-95"):
		return "mAP"
	case strings.Contains(f, "50"):
		return "mAP50"
	case strings.Contains(f, "acc"):
		return "Acc"
	}
	switch normalizeTask(task) {
	case "classify":
		return "Acc"
	case "segment":
		return "mAP"
	default:
		return "mAP"
	}
}
