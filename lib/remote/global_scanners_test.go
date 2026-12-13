package remote

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sundowndev/phoneinfoga/v2/lib/number"
)

func TestGlobalMetadataScanner(t *testing.T) {
	num, err := number.NewNumber("447400123456")
	require.NoError(t, err)

	s := NewGlobalMetadataScanner()
	assert.Equal(t, GlobalMetadata, s.Name())
	assert.NoError(t, s.DryRun(*num, ScannerOptions{}))

	res, err := s.Run(*num, ScannerOptions{})
	require.NoError(t, err)

	meta, ok := res.(GlobalMetadataScannerResponse)
	require.True(t, ok)
	assert.True(t, meta.Valid)
	assert.Equal(t, "GB", meta.RegionCode)
	assert.Equal(t, "Mobile", meta.LineType)
	assert.Equal(t, "+447400123456", meta.E164)
	assert.NotEmpty(t, meta.Timezones)
}

func TestOSINTLinksScanner(t *testing.T) {
	num, err := number.NewNumber("14155552671")
	require.NoError(t, err)

	s := NewOSINTLinksScanner()
	assert.Equal(t, OSINTLinks, s.Name())
	assert.NoError(t, s.DryRun(*num, ScannerOptions{}))

	res, err := s.Run(*num, ScannerOptions{})
	require.NoError(t, err)

	out, ok := res.(OSINTLinksScannerResponse)
	require.True(t, ok)
	assert.NotEmpty(t, out.CallerIDAndSpam)
	assert.NotEmpty(t, out.MessagingAndSocial)
	assert.NotEmpty(t, out.SearchEngines)
	assert.NotEmpty(t, out.RegionalDirectories)
}

func TestNewAPIScannersDryRunRequireKeys(t *testing.T) {
	num, err := number.NewNumber("14155552671")
	require.NoError(t, err)

	scanners := []struct {
		scanner Scanner
		envOpts ScannerOptions
	}{
		{NewNumLookupAPIScanner(nil), ScannerOptions{"NUMLOOKUPAPI_KEY": "test"}},
		{NewVeriphoneScanner(nil), ScannerOptions{"VERIPHONE_API_KEY": "test"}},
		{NewAbstractAPIScanner(nil), ScannerOptions{"ABSTRACT_API_KEY": "test"}},
		{NewIPQualityScoreScanner(nil), ScannerOptions{"IPQS_API_KEY": "test"}},
		{NewTwilioScanner(nil), ScannerOptions{"TWILIO_ACCOUNT_SID": "AC123", "TWILIO_AUTH_TOKEN": "tok"}},
	}

	for _, tc := range scanners {
		t.Run(tc.scanner.Name(), func(t *testing.T) {
			assert.Error(t, tc.scanner.DryRun(*num, ScannerOptions{}))
			assert.NoError(t, tc.scanner.DryRun(*num, tc.envOpts))
		})
	}
}
