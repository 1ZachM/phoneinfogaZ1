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

const AbstractAPI = "abstractapi"

type abstractAPIScanner struct {
	httpClient *http.Client
	baseURL    string
}

type AbstractAPIFormat struct {
	International string `json:"international,omitempty"`
	Local         string `json:"local,omitempty"`
}

type AbstractAPICountry struct {
	Code   string `json:"code,omitempty"`
	Name   string `json:"name,omitempty"`
	Prefix string `json:"prefix,omitempty"`
}

type AbstractAPIResponse struct {
	Phone    string             `json:"phone,omitempty" console:"Phone,omitempty"`
	Valid    bool               `json:"valid" console:"Valid"`
	Format   AbstractAPIFormat  `json:"format,omitempty"`
	Country  AbstractAPICountry `json:"country,omitempty"`
	Location string             `json:"location,omitempty" console:"Location,omitempty"`
	Type     string             `json:"type,omitempty" console:"Line type,omitempty"`
	Carrier  string             `json:"carrier,omitempty" console:"Carrier,omitempty"`
}

func NewAbstractAPIScanner(client *http.Client) Scanner {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &abstractAPIScanner{
		httpClient: client,
		baseURL:    "https://phonevalidation.abstractapi.com",
	}
}

func (s *abstractAPIScanner) Name() string {
	return AbstractAPI
}

func (s *abstractAPIScanner) Description() string {
	return "Global phone validation, carrier, location, and line type via AbstractAPI. Requires ABSTRACT_API_KEY."
}

func (s *abstractAPIScanner) DryRun(_ number.Number, opts ScannerOptions) error {
	if opts.GetStringEnv("ABSTRACT_API_KEY") == "" {
		return errors.New("ABSTRACT_API_KEY is not configured (set it in Settings)")
	}
	return nil
}

func (s *abstractAPIScanner) Run(n number.Number, opts ScannerOptions) (interface{}, error) {
	apiKey := opts.GetStringEnv("ABSTRACT_API_KEY")
	endpoint := fmt.Sprintf("%s/v1/?api_key=%s&phone=%s", s.baseURL, url.QueryEscape(apiKey), url.QueryEscape(n.E164))

	resp, err := s.httpClient.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errBody map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&errBody); err == nil {
			if errObj, ok := errBody["error"].(map[string]interface{}); ok {
				if msg, ok := errObj["message"].(string); ok && msg != "" {
					return nil, fmt.Errorf("abstractapi error (%d): %s", resp.StatusCode, msg)
				}
			}
		}
		return nil, fmt.Errorf("abstractapi returned HTTP %d", resp.StatusCode)
	}

	var result AbstractAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
