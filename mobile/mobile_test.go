package mobile

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMobileEmbeddedServer(t *testing.T) {
	cfgDir := t.TempDir()
	if err := SetConfigDir(cfgDir); err != nil {
		t.Fatalf("SetConfigDir failed: %v", err)
	}

	url, err := StartServer(0)
	if err != nil {
		t.Fatalf("StartServer failed: %v", err)
	}
	defer func() {
		if err := StopServer(); err != nil {
			t.Errorf("StopServer failed: %v", err)
		}
	}()

	if !strings.HasPrefix(url, "http://127.0.0.1:") {
		t.Fatalf("unexpected server URL: %s", url)
	}

	// 1. Verify embedded Vue web client index.html
	resp, err := http.Get(url + "/")
	if err != nil {
		t.Fatalf("GET / failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(string(body), "PhoneInfoga") && !strings.Contains(string(body), "app") {
		t.Fatalf("GET / did not look like embedded Vue client: %s", string(body))
	}

	// 2. Verify /api/ health endpoint
	resp, err = http.Get(url + "/api/")
	if err != nil {
		t.Fatalf("GET /api/ failed: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"success":true`) {
		t.Fatalf("GET /api/ unexpected response (%d): %s", resp.StatusCode, string(body))
	}

	// 3. Verify /api/v2/scanners includes new global scanners
	resp, err = http.Get(url + "/api/v2/scanners")
	if err != nil {
		t.Fatalf("GET /api/v2/scanners failed: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, want := range []string{"globalmetadata", "osintlinks", "numlookupapi", "veriphone", "abstractapi", "ipqualityscore", "twilio"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("GET /api/v2/scanners missing %q: %s", want, string(body))
		}
	}

	// 4. Verify POST /api/v2/numbers validates a sample phone number
	payload, _ := json.Marshal(map[string]string{"number": "14155552671"})
	resp, err = http.Post(url+"/api/v2/numbers", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("POST /api/v2/numbers failed: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"valid":true`) {
		t.Fatalf("POST /api/v2/numbers unexpected response (%d): %s", resp.StatusCode, string(body))
	}

	// 5. Verify GET/POST /api/v2/settings persists API keys to settings.json
	settingsPayload, _ := json.Marshal(map[string]interface{}{
		"values": map[string]string{
			"VERIPHONE_API_KEY": "demo-veriphone-key",
		},
	})
	resp, err = http.Post(url+"/api/v2/settings", "application/json", bytes.NewReader(settingsPayload))
	if err != nil {
		t.Fatalf("POST /api/v2/settings failed: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "demo-veriphone-key") {
		t.Fatalf("POST /api/v2/settings unexpected response (%d): %s", resp.StatusCode, string(body))
	}

	if _, err := os.Stat(filepath.Join(cfgDir, "settings.json")); err != nil {
		t.Fatalf("expected settings.json to be persisted: %v", err)
	}

	// Clean up test env var
	_ = SetEnv("VERIPHONE_API_KEY", "")
}
