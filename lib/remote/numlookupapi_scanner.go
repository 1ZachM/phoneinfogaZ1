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

const NumLookupAPI = "numlookupapi"

type numLookupAPIScanner struct {
	httpClient *http.Client
	baseURL    string
}

type NumLookupAPIResponse struct {
	Valid               bool   `json:"valid" console:"Valid"`
	Number              string `json:"number,omitempty" console:"Number,omitempty"`
	LocalFormat         string `json:"local_format,omitempty" console:"Local format,omitempty"`
	InternationalFormat string `json:"international_format,omitempty" console:"International format,omitempty"`
	CountryPrefix       string `json:"country_prefix,omitempty" console:"Country prefix,omitempty"`
	CountryCode         string `json:"country_code,omitempty" console:"Country code,omitempty"`
	CountryName         string `json:"country_name,omitempty" console:"Country name,omitempty"`
	Location            string `json:"location,omitempty" console:"Location,omitempty"`
	Carrier             string `json:"carrier,omitempty" console:"Carrier,omitempty"`
	LineType            string `json:"line_type,omitempty" console:"Line type,omitempty"`
}

func NewNumLookupAPIScanner(client *http.Client) Scanner {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &numLookupAPIScanner{
		httpClient: client,
		baseURL:    "https://api.numlookupapi.com",
	}
}

func (s *numLookupAPIScanner) Name() string {
	return NumLookupAPI
}

func (s *numLookupAPIScanner) Description() string {
	return "Worldwide phone validation, carrier, line type, and location lookup via NumLookupAPI (250 free requests/month). Requires NUMLOOKUPAPI_KEY."
}

func (s *numLookupAPIScanner) DryRun(_ number.Number, opts ScannerOptions) error {
	if opts.GetStringEnv("NUMLOOKUPAPI_KEY") == "" {
		return errors.New("NUMLOOKUPAPI_KEY is not configured (set it in Settings)")
	}
	return nil
}

func (s *numLookupAPIScanner) Run(n number.Number, opts ScannerOptions) (interface{}, error) {
	apiKey := opts.GetStringEnv("NUMLOOKUPAPI_KEY")
	endpoint := fmt.Sprintf("%s/v1/validate/%s", s.baseURL, url.PathEscape(n.E164))

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("apikey", apiKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errBody map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&errBody); err == nil {
			if msg, ok := errBody["message"].(string); ok && msg != "" {
				return nil, fmt.Errorf("numlookupapi error (%d): %s", resp.StatusCode, msg)
			}
		}
		return nil, fmt.Errorf("numlookupapi returned HTTP %d", resp.StatusCode)
	}

	var result NumLookupAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
