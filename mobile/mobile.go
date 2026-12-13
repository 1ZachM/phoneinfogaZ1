package mobile

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sundowndev/phoneinfoga/v2/build"
	"github.com/sundowndev/phoneinfoga/v2/lib/filter"
	"github.com/sundowndev/phoneinfoga/v2/web"
	"github.com/sundowndev/phoneinfoga/v2/web/v2/api/handlers"
)

var (
	mu         sync.Mutex
	httpServer *http.Server
	serverURL  string
)

// SetConfigDir sets the directory used to persist API key settings across restarts
// and loads any previously saved API keys into the process environment.
func SetConfigDir(dir string) error {
	if dir == "" {
		return nil
	}
	return handlers.SetSettingsFile(filepath.Join(dir, "settings.json"))
}

// SetEnv sets or clears an environment variable used by PhoneInfoga scanners
// (e.g., NUMVERIFY_API_KEY, NUMLOOKUPAPI_KEY, VERIPHONE_API_KEY, IPQS_API_KEY,
// ABSTRACT_API_KEY, TWILIO_ACCOUNT_SID, TWILIO_AUTH_TOKEN, GOOGLE_API_KEY, GOOGLECSE_CX).
func SetEnv(key, value string) error {
	if value == "" {
		return os.Unsetenv(key)
	}
	return os.Setenv(key, value)
}

// StartServer starts the embedded PhoneInfoga HTTP server and web client on 127.0.0.1.
// Pass port=0 to bind to an available ephemeral port automatically.
// Returns the base URL (e.g., "http://127.0.0.1:5000").
func StartServer(port int) (string, error) {
	mu.Lock()
	defer mu.Unlock()

	if httpServer != nil && serverURL != "" {
		return serverURL, nil
	}

	gin.SetMode(gin.ReleaseMode)

	f := filter.NewEngine()
	handlers.Init(f)

	srv, err := web.NewServer(false)
	if err != nil {
		return "", fmt.Errorf("failed to create server: %w", err)
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Fall back to ephemeral port if requested port is busy
		if port != 0 {
			ln, err = net.Listen("tcp", "127.0.0.1:0")
		}
		if err != nil {
			return "", fmt.Errorf("failed to listen: %w", err)
		}
	}

	tcpAddr := ln.Addr().(*net.TCPAddr)
	url := fmt.Sprintf("http://127.0.0.1:%d", tcpAddr.Port)

	s := &http.Server{
		Handler:           srv,
		ReadHeaderTimeout: 30 * time.Second,
	}

	httpServer = s
	serverURL = url

	go func() {
		if err := s.Serve(ln); err != nil && err != http.ErrServerClosed {
			mu.Lock()
			if httpServer == s {
				httpServer = nil
				serverURL = ""
			}
			mu.Unlock()
		}
	}()

	return url, nil
}

// StopServer gracefully stops the embedded HTTP server if it is running.
func StopServer() error {
	mu.Lock()
	s := httpServer
	httpServer = nil
	serverURL = ""
	mu.Unlock()

	if s == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.Shutdown(ctx)
}

// GetURL returns the running server URL or an empty string if not started.
func GetURL() string {
	mu.Lock()
	defer mu.Unlock()
	return serverURL
}

// Version returns the PhoneInfoga version string.
func Version() string {
	return build.String()
}
