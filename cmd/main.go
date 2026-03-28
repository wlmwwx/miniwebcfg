package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"miniwebcfg/config"
	"miniwebcfg/handlers"
	"miniwebcfg/middleware"
)

func getOutboundIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "0.0.0.0"
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

func getenv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func main() {
	configPath := getenv("CONFIG_PATH", "/etc/miniwebcfg/config.json")
	staticPath := getenv("STATIC_PATH", "./static")

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Printf("Warning: Failed to load config: %v, using defaults", err)
	}

	cfg.HTTPUser = getenv("HTTP_USER", cfg.HTTPUser)
	cfg.HTTPPass = getenv("HTTP_PASS", cfg.HTTPPass)
	cfg.Port = getenv("PORT", cfg.Port)
	cfg.BindAddr = getenv("BIND_ADDR", cfg.BindAddr)

	enableAuth := getenv("ENABLE_AUTH", "true")
	middleware.SetAuth(cfg.HTTPUser, cfg.HTTPPass)

	r := gin.Default()

	if enableAuth == "true" {
		r.Use(middleware.BasicAuth())
	}

	r.GET("/health", handlers.HealthCheck)

	api := r.Group("/api")
	{
		api.GET("/devices", handlers.GetDevices)
		api.GET("/wifi/networks", handlers.GetWiFiNetworks)
		api.GET("/wifi/status", handlers.GetWiFiStatus)
		api.POST("/wifi/connect", handlers.ConnectWiFi)
		api.POST("/wifi/toggle", handlers.SetWiFiStatus)
		api.GET("/connections", handlers.GetConnections)
		api.GET("/connections/:name", handlers.GetConnectionDetails)
		api.POST("/connections", handlers.CreateConnection)
		api.PUT("/connections/:name", handlers.ModifyConnection)
		api.DELETE("/connections/:name", handlers.DeleteConnection)
		api.POST("/connections/:name/up", handlers.UpConnection)
		api.POST("/connections/:name/down", handlers.DownConnection)
		api.POST("/devices/:interface/disconnect", handlers.DisconnectDevice)
		api.GET("/devices/:interface/status", handlers.GetDeviceStatus)
		api.GET("/routes", handlers.GetRoutes)
		api.POST("/routes", handlers.AddRoute)
		api.DELETE("/routes", handlers.DeleteRoute)
		api.GET("/settings", handlers.GetSettings)
		api.PUT("/settings", handlers.UpdateSettings)
	}

	if _, err := os.Stat(staticPath); err == nil {
		r.GET("/", func(c *gin.Context) {
			c.File(staticPath + "/index.html")
		})
		r.Static("/static", staticPath)
	} else {
		r.GET("/", func(c *gin.Context) {
			html := `<!DOCTYPE html>
<html>
<head>
    <title>Network Manager</title>
    <style>
        body { font-family: monospace; padding: 20px; }
        .section { margin: 20px 0; }
        pre { background: #f0f0f0; padding: 10px; }
    </style>
</head>
<body>
    <h1>Network Configuration</h1>
    <div class="section">
        <h2>Devices</h2>
        <button onclick="loadDevices()">Refresh</button>
        <pre id="devices"></pre>
    </div>
    <div class="section">
        <h2>WiFi Networks</h2>
        <button onclick="loadWiFi()">Scan</button>
        <pre id="wifi"></pre>
    </div>
    <div class="section">
        <h2>Connections</h2>
        <button onclick="loadConnections()">Refresh</button>
        <pre id="connections"></pre>
    </div>
    <script>
        async function loadDevices() {
            const res = await fetch('/api/devices');
            document.getElementById('devices').textContent = JSON.stringify(await res.json(), null, 2);
        }
        async function loadWiFi() {
            const res = await fetch('/api/wifi/networks');
            document.getElementById('wifi').textContent = JSON.stringify(await res.json(), null, 2);
        }
        async function loadConnections() {
            const res = await fetch('/api/connections');
            document.getElementById('connections').textContent = JSON.stringify(await res.json(), null, 2);
        }
    </script>
</body>
</html>`
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
		})
	}

	bindAddr := cfg.BindAddr
	if bindAddr == "" {
		bindAddr = getOutboundIP()
	}

	addr := fmt.Sprintf("%s:%s", bindAddr, cfg.Port)
	fmt.Printf("Starting server on http://%s\n", addr)
	fmt.Printf("UI available at http://%s\n", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
