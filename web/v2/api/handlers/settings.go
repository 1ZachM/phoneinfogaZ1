package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/sundowndev/phoneinfoga/v2/web/v2/api"
)

type SettingDefinition struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Scanner     string `json:"scanner"`
	Description string `json:"description"`
	Placeholder string `json:"placeholder"`
	DocsURL     string `json:"docsUrl,omitempty"`
	Secret      bool   `json:"secret"`
	Value       string `json:"value"`
	Configured  bool   `json:"configured"`
}

type GetSettingsResponse struct {
	Settings []SettingDefinition `json:"settings"`
}

type UpdateSettingsInput struct {
	Values map[string]string `json:"values" binding:"required"`
}

type UpdateSettingsResponse struct {
	Success  bool                `json:"success"`
	Settings []SettingDefinition `json:"settings"`
}

var (
	settingsMu       sync.RWMutex
	settingsFilePath string
)

var supportedSettings = []SettingDefinition{
	{
		Key:         "NUMLOOKUPAPI_KEY",
		Label:       "NumLookupAPI Key",
		Scanner:     "numlookupapi",
		Description: "Worldwide phone validation, carrier, line type & location (250 free/mo).",
		Placeholder: "Enter NumLookupAPI key",
		DocsURL:     "https://numlookupapi.com/",
		Secret:      true,
	},
	{
		Key:         "VERIPHONE_API_KEY",
		Label:       "Veriphone API Key",
		Scanner:     "veriphone",
		Description: "Global carrier, region & line-type lookup (1,000 free/mo).",
		Placeholder: "Enter Veriphone API key",
		DocsURL:     "https://veriphone.io/",
		Secret:      true,
	},
	{
		Key:         "IPQS_API_KEY",
		Label:       "IPQualityScore API Key",
		Scanner:     "ipqualityscore",
		Description: "Worldwide fraud score, active status, VoIP/spammer/leak & caller name (5,000 free/mo).",
		Placeholder: "Enter IPQualityScore API key",
		DocsURL:     "https://www.ipqualityscore.com/",
		Secret:      true,
	},
	{
		Key:         "ABSTRACT_API_KEY",
		Label:       "AbstractAPI Phone Key",
		Scanner:     "abstractapi",
		Description: "Global phone validation, carrier, location & line type (100 free requests).",
		Placeholder: "Enter AbstractAPI key",
		DocsURL:     "https://www.abstractapi.com/api/phone-validation-api",
		Secret:      true,
	},
	{
		Key:         "NUMVERIFY_API_KEY",
		Label:       "Numverify API Key",
		Scanner:     "numverify",
		Description: "APILayer Numverify worldwide carrier & location lookup.",
		Placeholder: "Enter Numverify APILayer key",
		DocsURL:     "https://apilayer.com/marketplace/number_verification-api",
		Secret:      true,
	},
	{
		Key:         "TWILIO_ACCOUNT_SID",
		Label:       "Twilio Account SID",
		Scanner:     "twilio",
		Description: "Twilio Account SID for Lookup v2 carrier & caller intelligence.",
		Placeholder: "ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
		DocsURL:     "https://www.twilio.com/docs/lookup/v2-api",
		Secret:      false,
	},
	{
		Key:         "TWILIO_AUTH_TOKEN",
		Label:       "Twilio Auth Token",
		Scanner:     "twilio",
		Description: "Twilio Auth Token paired with Account SID.",
		Placeholder: "Enter Twilio Auth Token",
		DocsURL:     "https://www.twilio.com/docs/lookup/v2-api",
		Secret:      true,
	},
	{
		Key:         "TWILIO_FIELDS",
		Label:       "Twilio Lookup Fields",
		Scanner:     "twilio",
		Description: "Comma-separated Twilio v2 fields (default: line_type_intelligence; optional: caller_name).",
		Placeholder: "line_type_intelligence",
		Secret:      false,
	},
	{
		Key:         "GOOGLE_API_KEY",
		Label:       "Google API Key (CSE)",
		Scanner:     "googlecse",
		Description: "Google Cloud API key for Custom Search Engine footprint scans.",
		Placeholder: "AIza...",
		DocsURL:     "https://developers.google.com/custom-search/v1/overview",
		Secret:      true,
	},
	{
		Key:         "GOOGLECSE_CX",
		Label:       "Google CSE Engine ID (CX)",
		Scanner:     "googlecse",
		Description: "Programmable Search Engine ID (cx) paired with Google API Key.",
		Placeholder: "Enter CSE cx ID",
		DocsURL:     "https://programmablesearchengine.google.com/",
		Secret:      false,
	},
	{
		Key:         "GOOGLECSE_MAX_RESULTS",
		Label:       "Google CSE Max Results",
		Scanner:     "googlecse",
		Description: "Maximum Google CSE results per query (1-100, default 10).",
		Placeholder: "10",
		Secret:      false,
	},
}

func isAllowedSettingKey(k string) bool {
	for _, s := range supportedSettings {
		if s.Key == k {
			return true
		}
	}
	return false
}

// SetSettingsFile configures the JSON file path used to persist API keys across restarts,
// and immediately loads any saved values into environment variables.
func SetSettingsFile(path string) error {
	settingsMu.Lock()
	settingsFilePath = path
	settingsMu.Unlock()

	if path == "" {
		return nil
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var saved map[string]string
	if err := json.Unmarshal(raw, &saved); err != nil {
		return err
	}

	for k, v := range saved {
		if !isAllowedSettingKey(k) {
			continue
		}
		v = strings.TrimSpace(v)
		if v == "" {
			_ = os.Unsetenv(k)
		} else {
			_ = os.Setenv(k, v)
		}
	}
	return nil
}

func persistCurrentSettingsLocked() error {
	if settingsFilePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(settingsFilePath), 0o700); err != nil {
		return err
	}
	data := make(map[string]string)
	for _, def := range supportedSettings {
		if val := strings.TrimSpace(os.Getenv(def.Key)); val != "" {
			data[def.Key] = val
		}
	}
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(settingsFilePath, encoded, 0o600)
}

func currentSettingsSnapshot() []SettingDefinition {
	out := make([]SettingDefinition, 0, len(supportedSettings))
	for _, def := range supportedSettings {
		val := strings.TrimSpace(os.Getenv(def.Key))
		item := def
		item.Value = val
		item.Configured = val != ""
		out = append(out, item)
	}
	return out
}

// GetSettings returns all configurable API key definitions and their current values.
func GetSettings(*gin.Context) *api.Response {
	settingsMu.RLock()
	snapshot := currentSettingsSnapshot()
	settingsMu.RUnlock()

	return &api.Response{
		Code: http.StatusOK,
		JSON: true,
		Data: GetSettingsResponse{
			Settings: snapshot,
		},
	}
}

// UpdateSettings updates and persists API keys for PhoneInfoga scanners.
func UpdateSettings(ctx *gin.Context) *api.Response {
	var input UpdateSettingsInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		return &api.Response{
			Code: http.StatusBadRequest,
			JSON: true,
			Data: api.ErrorResponse{Error: "Invalid settings payload"},
		}
	}

	settingsMu.Lock()
	for k, v := range input.Values {
		if !isAllowedSettingKey(k) {
			continue
		}
		v = strings.TrimSpace(v)
		if v == "" {
			_ = os.Unsetenv(k)
		} else {
			_ = os.Setenv(k, v)
		}
	}
	err := persistCurrentSettingsLocked()
	snapshot := currentSettingsSnapshot()
	settingsMu.Unlock()

	if err != nil {
		return &api.Response{
			Code: http.StatusInternalServerError,
			JSON: true,
			Data: api.ErrorResponse{Error: "Failed to save settings: " + err.Error()},
		}
	}

	return &api.Response{
		Code: http.StatusOK,
		JSON: true,
		Data: UpdateSettingsResponse{
			Success:  true,
			Settings: snapshot,
		},
	}
}
