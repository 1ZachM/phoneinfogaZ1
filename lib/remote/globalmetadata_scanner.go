package remote

import (
	"strings"

	"github.com/nyaruka/phonenumbers"
	"github.com/sundowndev/phoneinfoga/v2/lib/number"
)

const GlobalMetadata = "globalmetadata"

type globalMetadataScanner struct{}

type GlobalMetadataScannerResponse struct {
	Valid          bool     `json:"valid" console:"Valid"`
	Possible       bool     `json:"possible" console:"Possible"`
	RegionCode     string   `json:"region_code,omitempty" console:"Region code,omitempty"`
	LineType       string   `json:"line_type,omitempty" console:"Line type,omitempty"`
	Location       string   `json:"location,omitempty" console:"Location,omitempty"`
	Carrier        string   `json:"carrier,omitempty" console:"Carrier,omitempty"`
	Timezones      []string `json:"timezones,omitempty" console:"Timezones,omitempty"`
	RFC3966        string   `json:"rfc3966,omitempty" console:"RFC3966,omitempty"`
	E164           string   `json:"e164,omitempty" console:"E164,omitempty"`
	International  string   `json:"international,omitempty" console:"International,omitempty"`
	NationalFormat string   `json:"national_format,omitempty" console:"National format,omitempty"`
}

func NewGlobalMetadataScanner() Scanner {
	return &globalMetadataScanner{}
}

func (s *globalMetadataScanner) Name() string {
	return GlobalMetadata
}

func (s *globalMetadataScanner) Description() string {
	return "Offline worldwide metadata lookup (line type, geographic location, carrier, timezones) powered by libphonenumber — no API key required."
}

func (s *globalMetadataScanner) DryRun(_ number.Number, _ ScannerOptions) error {
	return nil
}

func formatNumberType(t phonenumbers.PhoneNumberType) string {
	switch t {
	case phonenumbers.FIXED_LINE:
		return "Fixed Line"
	case phonenumbers.MOBILE:
		return "Mobile"
	case phonenumbers.FIXED_LINE_OR_MOBILE:
		return "Fixed Line or Mobile"
	case phonenumbers.TOLL_FREE:
		return "Toll Free"
	case phonenumbers.PREMIUM_RATE:
		return "Premium Rate"
	case phonenumbers.SHARED_COST:
		return "Shared Cost"
	case phonenumbers.VOIP:
		return "VoIP"
	case phonenumbers.PERSONAL_NUMBER:
		return "Personal Number"
	case phonenumbers.PAGER:
		return "Pager"
	case phonenumbers.UAN:
		return "UAN"
	case phonenumbers.VOICEMAIL:
		return "Voicemail"
	default:
		return "Unknown"
	}
}

func (s *globalMetadataScanner) Run(n number.Number, _ ScannerOptions) (interface{}, error) {
	parsed, err := phonenumbers.Parse(n.E164, n.Country)
	if err != nil {
		return nil, err
	}

	location, _ := phonenumbers.GetGeocodingForNumber(parsed, "en")
	carrier, _ := phonenumbers.GetCarrierForNumber(parsed, "en")
	timezones, _ := phonenumbers.GetTimezonesForNumber(parsed)
	region := phonenumbers.GetRegionCodeForNumber(parsed)
	if region == "" {
		region = n.Country
	}

	var filteredTZ []string
	for _, tz := range timezones {
		if tz != "" && !strings.EqualFold(tz, "Etc/Unknown") {
			filteredTZ = append(filteredTZ, tz)
		}
	}

	return GlobalMetadataScannerResponse{
		Valid:          phonenumbers.IsValidNumber(parsed),
		Possible:       phonenumbers.IsPossibleNumber(parsed),
		RegionCode:     region,
		LineType:       formatNumberType(phonenumbers.GetNumberType(parsed)),
		Location:       location,
		Carrier:        carrier,
		Timezones:      filteredTZ,
		RFC3966:        phonenumbers.Format(parsed, phonenumbers.RFC3966),
		E164:           phonenumbers.Format(parsed, phonenumbers.E164),
		International:  phonenumbers.Format(parsed, phonenumbers.INTERNATIONAL),
		NationalFormat: phonenumbers.Format(parsed, phonenumbers.NATIONAL),
	}, nil
}
