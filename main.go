package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

var AppName = "ipv6-mobile-server"
var AppVersion = "v0.0.1"

// Response structure for JSON API endpoints
type StatusResponse struct {
	Status    string `json:"status"`
	IPv6      bool   `json:"ipv6"`
	Timestamp string `json:"timestamp"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// Middleware: Logging
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Printf("[%s] %s %s from %s",
			start.Format("15:04:05"),
			r.Method,
			r.URL.Path,
			r.RemoteAddr)

		next.ServeHTTP(w, r)

		log.Printf("[%s] Completed in %v",
			start.Format("15:04:05"),
			time.Since(start))
	})
}

// Middleware: Basic Authentication (optional)
func basicAuthMiddleware(username, password string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if username == "" || password == "" {
			next.ServeHTTP(w, r)
			return
		}

		user, pass, ok := r.BasicAuth()
		if !ok || user != username || pass != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Main handler for the root endpoint
func rootHandler(w http.ResponseWriter, r *http.Request) {
	localAddr := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	clientIP := r.RemoteAddr
	protocol := r.Proto

	response := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go IPv6 Server</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
            background: #f5f5f5;
            color: #333;
        }
        .container {
            background: white;
            border-radius: 10px;
            padding: 30px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #0066cc;
            border-bottom: 2px solid #0066cc;
            padding-bottom: 10px;
        }
        .info {
            margin: 20px 0;
            padding: 15px;
            background: #f8f9fa;
            border-radius: 5px;
            border-left: 4px solid #0066cc;
        }
        .label {
            font-weight: bold;
            color: #555;
        }
        .value {
            font-family: 'Courier New', monospace;
            color: #0066cc;
            word-break: break-all;
        }
        .badge {
            display: inline-block;
            padding: 4px 12px;
            background: #28a745;
            color: white;
            border-radius: 20px;
            font-size: 14px;
            font-weight: bold;
        }
        .footer {
            margin-top: 30px;
            font-size: 14px;
            color: #999;
            text-align: center;
        }
        a {
            color: #0066cc;
            text-decoration: none;
        }
        a:hover {
            text-decoration: underline;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 Go IPv6 Server</h1>
        <p><span class="badge">✓ IPv6 Enabled</span></p>

        <div class="info">
            <p><span class="label">Server Address:</span><br>
            <span class="value">%s</span></p>

            <p><span class="label">Your IP Address:</span><br>
            <span class="value">%s</span></p>

            <p><span class="label">Protocol:</span><br>
            <span class="value">%s</span></p>

            <p><span class="label">Current Time:</span><br>
            <span class="value">%s</span></p>

            <p><span class="label">Go Version:</span><br>
            <span class="value">%s</span></p>

            <p><span class="label">System Info:</span><br>
            <span class="value">%s / %s</span></p>
        </div>

        <p>📡 Available endpoints:</p>
        <ul>
            <li><a href="/">/</a> - This page</li>
            <li><a href="/api/status">/api/status</a> - JSON status</li>
            <li><a href="/api/headers">/api/headers</a> - Request headers (JSON)</li>
            <li><a href="/api/echo?msg=hello">/api/echo?msg=hello</a> - Echo message</li>
            <li><a href="/health">/health</a> - Health check</li>
        </ul>

        <div class="footer">
            <p>Server running on port 8080 • All IPv6 interfaces</p>
        </div>
    </div>
</body>
</html>`,
		localAddr.String(),
		clientIP,
		protocol,
		time.Now().Format("2006-01-02 15:04:05 MST"),
		runtime.Version(),
		runtime.GOOS,
		runtime.GOARCH,
	)

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Server", "Go-IPv6-Server/1.0")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
}

// API: Status endpoint
func statusHandler(w http.ResponseWriter, r *http.Request) {
	status := StatusResponse{
		Status:    "online",
		IPv6:      true,
		Timestamp: time.Now().Format(time.RFC3339),
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Server", "Go-IPv6-Server/1.0")
	json.NewEncoder(w).Encode(status)
}

// API: Headers handler
func headersHandler(w http.ResponseWriter, r *http.Request) {
	headers := make(map[string]string)
	for name, values := range r.Header {
		if len(values) > 0 {
			headers[name] = values[0]
		}
	}

	headers["X-Forwarded-For"] = r.RemoteAddr
	headers["X-Request-Method"] = r.Method
	headers["X-Request-URL"] = r.URL.String()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Server", "Go-IPv6-Server/1.0")
	json.NewEncoder(w).Encode(headers)
}

// API: Echo handler
func echoHandler(w http.ResponseWriter, r *http.Request) {
	msg := r.URL.Query().Get("msg")
	if msg == "" {
		msg = "Hello from IPv6 server!"
	}

	response := map[string]interface{}{
		"message":   msg,
		"timestamp": time.Now().Format(time.RFC3339),
		"from_ip":   r.RemoteAddr,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Server", "Go-IPv6-Server/1.0")
	json.NewEncoder(w).Encode(response)
}

// Health check endpoint
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
}

func main() {
	fmt.Printf("%s %s", AppName, AppVersion)
	// Configuration (can be set via environment variables)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	authUsername := os.Getenv("AUTH_USERNAME")
	authPassword := os.Getenv("AUTH_PASSWORD")

	// Create router
	mux := http.NewServeMux()

	// Register handlers
	mux.HandleFunc("/", rootHandler)
	mux.HandleFunc("/api/status", statusHandler)
	mux.HandleFunc("/api/headers", headersHandler)
	mux.HandleFunc("/api/echo", echoHandler)
	mux.HandleFunc("/health", healthHandler)

	// Apply middleware
	var handler http.Handler = mux
	handler = loggingMiddleware(handler)
	handler = basicAuthMiddleware(authUsername, authPassword, handler)

	// Create server
	server := &http.Server{
		Addr:         "[::]:" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Print startup banner
	printBanner(port, authUsername, authPassword)

	// Start the server
	log.Printf("Server starting on [::]:%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func printBanner(port, authUsername, authPassword string) {
	const boxWidth = 58

	// Top border
	fmt.Println()
	fmt.Printf("╔%s╗\n", strings.Repeat("═", boxWidth-2))

	// Title - FIXED: added leading spaces to match other lines
	title := "            🚀 GO IPv6 WEB SERVER"
	// The emoji takes 2 display columns, so we need to pad less
	titleLen := len(title) + 1 // +1 for the emoji width difference
	padding := boxWidth - 2 - titleLen
	if padding < 0 {
		padding = 0
	}
	fmt.Printf("║%s%s║\n", title, strings.Repeat(" ", padding))

	// Separator
	fmt.Printf("╠%s╣\n", strings.Repeat("═", boxWidth-2))

	// Lines with dynamic content
	lines := []string{
		fmt.Sprintf("  Listening on:  [::]:%s", port),
		"  Protocol:      IPv6 (all interfaces)",
		fmt.Sprintf("  Go Version:    %s", runtime.Version()),
		fmt.Sprintf("  OS/Arch:       %s/%s", runtime.GOOS, runtime.GOARCH),
	}

	for _, line := range lines {
		padding := boxWidth - 2 - len(line)
		if padding < 0 {
			padding = 0
		}
		fmt.Printf("║%s%s║\n", line, strings.Repeat(" ", padding))
	}

	// Separator
	fmt.Printf("╠%s╣\n", strings.Repeat("═", boxWidth-2))

	// Endpoints section - FIXED: added proper leading spaces
	endpoints := []string{
		"  📡 Available endpoints:", // This already has 2 leading spaces
		"    GET /              - HTML page",
		"    GET /api/status    - JSON status",
		"    GET /api/headers   - JSON headers",
		"    GET /api/echo?msg= - Echo message",
		"    GET /health        - Health check",
	}

	for _, line := range endpoints {
		// For lines with emojis, add extra padding adjustment
		lineLen := len(line)
		if strings.Contains(line, "📡") {
			lineLen = lineLen + 1 // emoji takes 2 columns, len counts as 1
		}
		padding := boxWidth - 2 - lineLen
		if padding < 0 {
			padding = 0
		}
		fmt.Printf("║%s%s║\n", line, strings.Repeat(" ", padding))
	}

	// Separator
	fmt.Printf("╠%s╣\n", strings.Repeat("═", boxWidth-2))

	// Test section - FIXED: added proper leading spaces
	testLines := []string{
		"  🧪 Test locally:", // This already has 2 leading spaces
		fmt.Sprintf("    curl -6 http://[::1]:%s", port),
		fmt.Sprintf("    curl -6 http://[::1]:%s/api/status", port),
	}

	for _, line := range testLines {
		lineLen := len(line)
		if strings.Contains(line, "🧪") {
			lineLen = lineLen + 1 // emoji takes 2 columns, len counts as 1
		}
		padding := boxWidth - 2 - lineLen
		if padding < 0 {
			padding = 0
		}
		fmt.Printf("║%s%s║\n", line, strings.Repeat(" ", padding))
	}

	// Auth section if enabled
	if authUsername != "" && authPassword != "" {
		fmt.Printf("╠%s╣\n", strings.Repeat("═", boxWidth-2))
		authLines := []string{
			"  🔒 Authentication ENABLED",
			fmt.Sprintf("    Use -u %s:%s in curl", authUsername, authPassword),
		}
		for _, line := range authLines {
			lineLen := len(line)
			if strings.Contains(line, "🔒") {
				lineLen = lineLen + 1
			}
			padding := boxWidth - 2 - lineLen
			if padding < 0 {
				padding = 0
			}
			fmt.Printf("║%s%s║\n", line, strings.Repeat(" ", padding))
		}
	}

	// Bottom border
	fmt.Printf("╚%s╝\n", strings.Repeat("═", boxWidth-2))
	fmt.Println()

	// Print IPv6 addresses
	printIPv6Addresses(port)
}

func printIPv6Addresses(port string) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return
	}

	fmt.Println("📡 Your IPv6 addresses (for external access):")
	found := false
	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP
			if ip.IsGlobalUnicast() && ip.To4() == nil {
				fmt.Printf("  • http://[%s]:%s\n", ip.String(), port)
				found = true
			}
		}
	}
	if !found {
		fmt.Println("  • No global IPv6 address found.")
		fmt.Println("  • Your carrier may not have assigned one.")
	}
	fmt.Println()
}
