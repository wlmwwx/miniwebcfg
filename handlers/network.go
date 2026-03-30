package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"miniwebcfg/nmcli"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func respondSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Success: true, Data: data})
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, APIResponse{Success: false, Error: message})
}

func GetDevices(c *gin.Context) {
	devices, err := nmcli.ListDevices()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, devices)
}

func GetWiFiNetworks(c *gin.Context) {
	iface := c.Query("interface")
	networks, err := nmcli.ListWiFiNetworks(iface)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, networks)
}

func GetConnections(c *gin.Context) {
	connections, err := nmcli.ListConnections()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, connections)
}

func GetConnectionDetails(c *gin.Context) {
	name := c.Param("name")
	details, err := nmcli.GetConnectionDetails(name)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, details)
}

type WiFiConnectRequest struct {
	SSID      string `json:"ssid" binding:"required"`
	Password  string `json:"password"`
	Interface string `json:"interface,omitempty"`
}

func ConnectWiFi(c *gin.Context) {
	var req WiFiConnectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	err := nmcli.ConnectWiFi(req.SSID, req.Password, req.Interface)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Connected to " + req.SSID})
}

type CreateConnectionRequest struct {
	Name        string `json:"name" binding:"required"`
	SSID        string `json:"ssid,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Security    string `json:"security,omitempty"`
	Password    string `json:"password,omitempty"`
	IPAddress   string `json:"ip_address,omitempty"`
	Gateway     string `json:"gateway,omitempty"`
	DNS         string `json:"dns,omitempty"`
	AutoConnect bool   `json:"auto_connect"`
	Type        string `json:"type" binding:"required"`
}

func CreateConnection(c *gin.Context) {
	var req CreateConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	var err error
	if req.Type == "wifi" {
		details := nmcli.WiFiConnectionDetails{
			SSID:        req.SSID,
			Mode:        req.Mode,
			Security:    req.Security,
			Password:    req.Password,
			IPAddress:   req.IPAddress,
			Gateway:     req.Gateway,
			DNS:         req.DNS,
			AutoConnect: req.AutoConnect,
		}
		err = nmcli.CreateWiFiConnection(req.Name, details)
	} else if req.Type == "ethernet" {
		details := nmcli.EthernetConnectionDetails{
			IPAddress:   req.IPAddress,
			Gateway:     req.Gateway,
			DNS:         req.DNS,
			AutoConnect: req.AutoConnect,
		}
		err = nmcli.CreateEthernetConnection(req.Name, details)
	} else {
		respondError(c, http.StatusBadRequest, "Invalid connection type")
		return
	}

	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Connection created: " + req.Name})
}

func ModifyConnection(c *gin.Context) {
	name := c.Param("name")
	var req CreateConnectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	var err error
	details, err := nmcli.GetConnectionDetails(name)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	connType := details["connection.type"]
	if connType == "802-11-wireless" || req.Type == "wifi" {
		wifiDetails := nmcli.WiFiConnectionDetails{
			IPAddress:   req.IPAddress,
			Gateway:     req.Gateway,
			DNS:         req.DNS,
			AutoConnect: req.AutoConnect,
		}
		if req.Password != "" {
			wifiDetails.Password = req.Password
		}
		err = nmcli.ModifyWiFiConnection(name, wifiDetails)
	} else if connType == "802-3-ethernet" || req.Type == "ethernet" {
		ethDetails := nmcli.EthernetConnectionDetails{
			IPAddress:   req.IPAddress,
			Gateway:     req.Gateway,
			DNS:         req.DNS,
			AutoConnect: req.AutoConnect,
		}
		err = nmcli.ModifyEthernetConnection(name, ethDetails)
	} else {
		respondError(c, http.StatusBadRequest, "Unknown connection type")
		return
	}

	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Connection modified: " + name})
}

func DeleteConnection(c *gin.Context) {
	name := c.Param("name")
	err := nmcli.DeleteConnection(name)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Connection deleted: " + name})
}

func UpConnection(c *gin.Context) {
	name := c.Param("name")
	err := nmcli.UpConnection(name)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Connection activated: " + name})
}

func DownConnection(c *gin.Context) {
	name := c.Param("name")
	err := nmcli.DownConnection(name)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Connection deactivated: " + name})
}

func DisconnectDevice(c *gin.Context) {
	iface := c.Param("interface")
	err := nmcli.DisconnectDevice(iface)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Device disconnected: " + iface})
}

func ConnectDevice(c *gin.Context) {
	iface := c.Param("interface")
	err := nmcli.ConnectDevice(iface)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Device connected: " + iface})
}

func GetDeviceStatus(c *gin.Context) {
	iface := c.Param("interface")
	status, err := nmcli.GetDeviceStatus(iface)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, status)
}

func GetWiFiStatus(c *gin.Context) {
	enabled, err := nmcli.WiFiEnabled()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"enabled": enabled})
}

type WiFiToggleRequest struct {
	Enabled bool `json:"enabled"`
}

func SetWiFiStatus(c *gin.Context) {
	var req WiFiToggleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	err := nmcli.SetWiFiEnabled(req.Enabled)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"enabled": req.Enabled})
}

func HealthCheck(c *gin.Context) {
	respondSuccess(c, gin.H{"status": "ok"})
}

func GetInterfaces(c *gin.Context) {
	ifaces, err := nmcli.GetInterfaces()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, ifaces)
}

func GetRoutes(c *gin.Context) {
	iface := c.Query("interface")
	var routes interface{}
	var err error

	if iface != "" {
		routes, err = nmcli.GetDeviceRoutes(iface)
	} else {
		routes, err = nmcli.ListRoutes()
	}

	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, routes)
}

type AddRouteRequest struct {
	Interface   string `json:"interface"`
	Destination string `json:"destination" binding:"required"`
	Gateway     string `json:"gateway"`
	Metric      string `json:"metric"`
}

func AddRoute(c *gin.Context) {
	var req AddRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	err := nmcli.AddRoute(req.Interface, req.Destination, req.Gateway, req.Metric)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Route added"})
}

type DeleteRouteRequest struct {
	Connection  string `json:"connection" binding:"required"`
	Destination string `json:"destination" binding:"required"`
}

func DeleteRoute(c *gin.Context) {
	var req DeleteRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	err := nmcli.DeleteRoute(req.Connection, req.Destination)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"message": "Route deleted"})
}
