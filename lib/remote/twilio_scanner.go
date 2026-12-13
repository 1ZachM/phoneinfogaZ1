package remote

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/sundowndev/phoneinfoga/v2/lib/number"
)

const Twilio = "twilio"

type twilioScanner struct {
	httpClient *http.Client
	baseURL    string
}

type TwilioLookupResponse struct {
	CallingCountryCode   string                 `json:"calling_country_code,omitempty"`
	CountryCode          string                 `json:"country_code,omitempty"`
	PhoneNumber          string                 `json:"phone_number,omitempty"`
	NationalFormat       string                 `json:"national_format,omitempty"`
	Valid                bool                   `json:"valid"`
	ValidationErrors     []string               `json:"validation_errors,omitempty"`
	CallerName           map[string]interface{} `json:"caller_name,omitempty"`
	LineTypeIntelligence map[string]interface{} `json:"line_type_intelligence,omitempty"`
}

func NewTwilioScanner(client *http.Client) Scanner {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &twilioScanner{
		httpClient: client,
		baseURL:    "https://lookups.twilio.com",
	}
}

func (s *twilioScanner) Name() string {
	return Twilio
}

func (s *twilioScanner) Description() string {
	return "Global Twilio Lookup v2 (carrier, line type intelligence, and optional caller name CNAM). Requires TWILIO_ACCOUNT_SID and TWILIO_AUTH_TOKEN."
}

func (s *twilioScanner) DryRun(_ number.Number, opts ScannerOptions) error {
	if opts.GetStringEnv("TWILIO_ACCOUNT_SID") == "" || opts.GetStringEnv("TWILIO_AUTH_TOKEN") == "" {
		return errors.New("TWILIO_ACCOUNT_SID and TWILIO_AUTH_TOKEN are not configured (set them in Settings)")
	}
	return nil
}

func (s *twilioScanner) Run(n number.Number, opts ScannerOptions) (interface{}, error) {
	sid := opts.GetStringEnv("TWILIO_ACCOUNT_SID")
	token := opts.GetStringEnv("TWILIO_AUTH_TOKEN")
	fields := opts.GetStringEnv("TWILIO_FIELDS")
	if fields == "" {
		fields = "line_type_intelligence"
	}

	endpoint := fmt.Sprintf("%s/v2/PhoneNumbers/%s?Fields=%s", s.baseURL, url.PathEscape(n.E164), url.QueryEscape(fields))

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(sid, token)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errBody map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&errBody); err == nil {
			if msg, ok := errBody["message"].(string); ok && msg != "" {
				return nil, fmt.Errorf("twilio error (%d): %s", resp.StatusCode, msg)
			}
		}
		return nil, fmt.Errorf("twilio returned HTTP %d", resp.StatusCode)
	}

	var result TwilioLookupResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
