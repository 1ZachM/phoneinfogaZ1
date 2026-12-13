package mobile

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestMobileEmbeddedServer(t *testing.T) {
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

	// 3. Verify /api/v2/scanners lists scanners
	resp, err = http.Get(url + "/api/v2/scanners")
	if err != nil {
		t.Fatalf("GET /api/v2/scanners failed: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "googlesearch") {
		t.Fatalf("GET /api/v2/scanners unexpected response (%d): %s", resp.StatusCode, string(body))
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

	// 5. Verify SetEnv works
	if err := SetEnv("NUMVERIFY_API_KEY", "test-key"); err != nil {
		t.Fatalf("SetEnv failed: %v", err)
	}
	if err := SetEnv("NUMVERIFY_API_KEY", ""); err != nil {
		t.Fatalf("SetEnv unset failed: %v", err)
	}
}
