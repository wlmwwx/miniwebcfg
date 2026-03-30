package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"miniwebcfg/config"
	"miniwebcfg/handlers"
	"miniwebcfg/middleware"

	"embed"
)

//go:embed static
var staticFS embed.FS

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
	staticPath := getenv("STATIC_PATH", "")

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
		api.POST("/devices/:interface/connect", handlers.ConnectDevice)
		api.POST("/devices/:interface/disconnect", handlers.DisconnectDevice)
		api.GET("/devices/:interface/status", handlers.GetDeviceStatus)
		api.GET("/routes", handlers.GetRoutes)
		api.POST("/routes", handlers.AddRoute)
		api.DELETE("/routes", handlers.DeleteRoute)
		api.GET("/settings", handlers.GetSettings)
		api.PUT("/settings", handlers.UpdateSettings)
		api.GET("/apn", handlers.GetAPN)
		api.PUT("/apn", handlers.UpdateAPN)
		api.GET("/interfaces", handlers.GetInterfaces)
	}

	if staticPath != "" {
		if _, err := os.Stat(staticPath); err == nil {
			r.GET("/", func(c *gin.Context) {
				c.File(staticPath + "/index.html")
			})
			r.Static("/static", staticPath)
		} else {
			r.GET("/", func(c *gin.Context) {
				data, err := staticFS.ReadFile("static/index.html")
				if err != nil {
					c.String(500, "Internal error")
					return
				}
				c.Data(200, "text/html; charset=utf-8", data)
			})
		}
	} else {
		r.GET("/", func(c *gin.Context) {
			data, err := staticFS.ReadFile("static/index.html")
			if err != nil {
				c.String(500, "Internal error")
				return
			}
			c.Data(200, "text/html; charset=utf-8", data)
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
