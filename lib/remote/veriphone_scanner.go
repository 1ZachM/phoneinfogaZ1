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

const Veriphone = "veriphone"

type veriphoneScanner struct {
	httpClient *http.Client
	baseURL    string
}

type VeriphoneResponse struct {
	Status              string `json:"status,omitempty" console:"Status,omitempty"`
	Phone               string `json:"phone,omitempty" console:"Phone,omitempty"`
	PhoneValid          bool   `json:"phone_valid" console:"Valid"`
	PhoneType           string `json:"phone_type,omitempty" console:"Line type,omitempty"`
	PhoneRegion         string `json:"phone_region,omitempty" console:"Region,omitempty"`
	Country             string `json:"country,omitempty" console:"Country,omitempty"`
	CountryCode         string `json:"country_code,omitempty" console:"Country code,omitempty"`
	CountryPrefix       string `json:"country_prefix,omitempty" console:"Country prefix,omitempty"`
	InternationalNumber string `json:"international_number,omitempty" console:"International,omitempty"`
	LocalNumber         string `json:"local_number,omitempty" console:"Local,omitempty"`
	E164                string `json:"e164,omitempty" console:"E164,omitempty"`
	Carrier             string `json:"carrier,omitempty" console:"Carrier,omitempty"`
}

func NewVeriphoneScanner(client *http.Client) Scanner {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &veriphoneScanner{
		httpClient: client,
		baseURL:    "https://api.veriphone.io",
	}
}

func (s *veriphoneScanner) Name() string {
	return Veriphone
}

func (s *veriphoneScanner) Description() string {
	return "Global carrier, line type, and region verification via Veriphone (1,000 free requests/month). Requires VERIPHONE_API_KEY."
}

func (s *veriphoneScanner) DryRun(_ number.Number, opts ScannerOptions) error {
	if opts.GetStringEnv("VERIPHONE_API_KEY") == "" {
		return errors.New("VERIPHONE_API_KEY is not configured (set it in Settings)")
	}
	return nil
}

func (s *veriphoneScanner) Run(n number.Number, opts ScannerOptions) (interface{}, error) {
	apiKey := opts.GetStringEnv("VERIPHONE_API_KEY")
	endpoint := fmt.Sprintf("%s/v2/verify?phone=%s&key=%s", s.baseURL, url.QueryEscape(n.E164), url.QueryEscape(apiKey))

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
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
				return nil, fmt.Errorf("veriphone error (%d): %s", resp.StatusCode, msg)
			}
		}
		return nil, fmt.Errorf("veriphone returned HTTP %d", resp.StatusCode)
	}

	var result VeriphoneResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
