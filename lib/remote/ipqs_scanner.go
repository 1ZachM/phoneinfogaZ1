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

const IPQualityScore = "ipqualityscore"

type ipqsScanner struct {
	httpClient *http.Client
	baseURL    string
}

type IPQSResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message,omitempty"`
	Formatted    string `json:"formatted,omitempty"`
	LocalFormat  string `json:"local_format,omitempty"`
	Valid        bool   `json:"valid"`
	Active       bool   `json:"active"`
	ActiveStatus string `json:"active_status,omitempty"`
	FraudScore   int    `json:"fraud_score"`
	RecentAbuse  bool   `json:"recent_abuse"`
	VOIP         bool   `json:"VOIP"`
	Prepaid      bool   `json:"prepaid"`
	Risky        bool   `json:"risky"`
	Spammer      bool   `json:"spammer"`
	Leaked       bool   `json:"leaked"`
	DoNotCall    bool   `json:"do_not_call"`
	Carrier      string `json:"carrier,omitempty"`
	LineType     string `json:"line_type,omitempty"`
	Country      string `json:"country,omitempty"`
	Region       string `json:"region,omitempty"`
	City         string `json:"city,omitempty"`
	ZipCode      string `json:"zip_code,omitempty"`
	Timezone     string `json:"timezone,omitempty"`
	DialingCode  int    `json:"dialing_code,omitempty"`
	Name         string `json:"name,omitempty"`
}

func NewIPQualityScoreScanner(client *http.Client) Scanner {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &ipqsScanner{
		httpClient: client,
		baseURL:    "https://www.ipqualityscore.com",
	}
}

func (s *ipqsScanner) Name() string {
	return IPQualityScore
}

func (s *ipqsScanner) Description() string {
	return "Worldwide fraud score, active line status, VoIP/prepaid/spammer/data-leak detection, carrier, and caller name via IPQualityScore (5,000 free requests/month). Requires IPQS_API_KEY."
}

func (s *ipqsScanner) DryRun(_ number.Number, opts ScannerOptions) error {
	if opts.GetStringEnv("IPQS_API_KEY") == "" {
		return errors.New("IPQS_API_KEY is not configured (set it in Settings)")
	}
	return nil
}

func (s *ipqsScanner) Run(n number.Number, opts ScannerOptions) (interface{}, error) {
	apiKey := opts.GetStringEnv("IPQS_API_KEY")
	endpoint := fmt.Sprintf("%s/api/json/phone/%s/%s", s.baseURL, url.PathEscape(apiKey), url.PathEscape(n.E164))

	resp, err := s.httpClient.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ipqualityscore returned HTTP %d", resp.StatusCode)
	}

	var result IPQSResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if !result.Success && result.Message != "" {
		return nil, fmt.Errorf("ipqualityscore error: %s", result.Message)
	}
	return result, nil
}
