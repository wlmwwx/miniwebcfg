package nmcli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type NetworkInterface struct {
	Name  string `json:"name"`
	IP    string `json:"ip,omitempty"`
	MAC   string `json:"mac,omitempty"`
	Flags string `json:"flags"`
}

func GetInterfaces() ([]NetworkInterface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces: %w", err)
	}

	var result []NetworkInterface
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		netIface := NetworkInterface{
			Name:  iface.Name,
			Flags: iface.Flags.String(),
		}

		if len(iface.HardwareAddr) > 0 {
			netIface.MAC = iface.HardwareAddr.String()
		}

		addrs, err := iface.Addrs()
		if err == nil && len(addrs) > 0 {
			for _, addr := range addrs {
				if ip, _, err := net.ParseCIDR(addr.String()); err == nil {
					if ip.To4() != nil {
						netIface.IP = ip.String()
						break
					}
				}
			}
		}

		result = append(result, netIface)
	}

	return result, nil
}

type Device struct {
	Device     string `json:"device"`
	Type       string `json:"type"`
	State      string `json:"state"`
	Connection string `json:"connection,omitempty"`
}

type WiFiNetwork struct {
	SSID     string `json:"ssid"`
	Mode     string `json:"mode"`
	Chan     int    `json:"chan"`
	Rate     string `json:"rate"`
	Signal   int    `json:"signal"`
	Bars     string `json:"bars"`
	Security string `json:"security"`
}

type Connection struct {
	Name   string `json:"name"`
	UUID   string `json:"uuid"`
	Type   string `json:"type"`
	Device string `json:"device,omitempty"`
	State  string `json:"state"`
}

type WiFiConnectionDetails struct {
	SSID        string `json:"ssid,omitempty"`
	Mode        string `json:"mode,omitempty"`
	Security    string `json:"security,omitempty"`
	Password    string `json:"password,omitempty"`
	IPAddress   string `json:"ip_address,omitempty"`
	Gateway     string `json:"gateway,omitempty"`
	DNS         string `json:"dns,omitempty"`
	AutoConnect bool   `json:"auto_connect"`
}

type EthernetConnectionDetails struct {
	IPAddress   string `json:"ip_address,omitempty"`
	Gateway     string `json:"gateway,omitempty"`
	DNS         string `json:"dns,omitempty"`
	AutoConnect bool   `json:"auto_connect"`
}

func execNmcli(args ...string) (string, error) {
	cmd := exec.Command("nmcli", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String()

	if err != nil {
		if stderr.Len() > 0 {
			return "", fmt.Errorf("nmcli error: %s", strings.TrimSpace(stderr.String()))
		}
		return "", err
	}

	return output, nil
}

func ListDevices() ([]Device, error) {
	output, err := execNmcli("-t", "device")
	if err != nil {
		return nil, err
	}

	var devices []Device
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) >= 3 {
			devices = append(devices, Device{
				Device: fields[0],
				Type:   fields[1],
				State:  fields[2],
			})
		}
	}

	return devices, nil
}

func ListWiFiNetworks(interfaceName string) ([]WiFiNetwork, error) {
	var output string
	var err error

	if interfaceName != "" {
		output, err = execNmcli("-t", "-f", "SSID,MODE,CHAN,RATE,SIGNAL,BARS,SECURITY", "device", "wifi", "list", "ifname", interfaceName)
	} else {
		output, err = execNmcli("-t", "-f", "SSID,MODE,CHAN,RATE,SIGNAL,BARS,SECURITY", "device", "wifi", "list")
	}

	if err != nil {
		return nil, err
	}

	var networks []WiFiNetwork
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) >= 7 {
			chanNum, _ := strconv.Atoi(fields[2])
			signal, _ := strconv.Atoi(fields[4])
			networks = append(networks, WiFiNetwork{
				SSID:     fields[0],
				Mode:     fields[1],
				Chan:     chanNum,
				Rate:     fields[3],
				Signal:   signal,
				Bars:     fields[5],
				Security: fields[6],
			})
		}
	}

	return networks, nil
}

func ListConnections() ([]Connection, error) {
	output, err := execNmcli("-t", "-f", "NAME,UUID,TYPE,DEVICE,STATE", "connection", "show")
	if err != nil {
		return nil, err
	}

	var connections []Connection
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) >= 4 {
			device := ""
			state := ""
			if len(fields) > 4 {
				device = fields[3]
				state = fields[4]
			} else if len(fields) == 4 {
				state = fields[3]
			}
			connections = append(connections, Connection{
				Name:   fields[0],
				UUID:   fields[1],
				Type:   fields[2],
				Device: device,
				State:  state,
			})
		}
	}

	return connections, nil
}

func GetConnectionDetails(connectionName string) (map[string]string, error) {
	output, err := execNmcli("-t", "-f", "all", "connection", "show", connectionName)
	if err != nil {
		return nil, err
	}

	details := make(map[string]string)
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		fields := strings.SplitN(line, ":", 2)
		if len(fields) == 2 {
			details[fields[0]] = fields[1]
		}
	}

	return details, nil
}

func ConnectWiFi(ssid, password, interfaceName string) error {
	var args []string
	if interfaceName != "" {
		args = []string{"device", "wifi", "connect", ssid, "password", password, "ifname", interfaceName}
	} else {
		args = []string{"device", "wifi", "connect", ssid, "password", password}
	}

	_, err := execNmcli(args...)
	return err
}

func DisconnectDevice(interfaceName string) error {
	// Check if device is already disconnected
	status, err := GetDeviceStatus(interfaceName)
	if err != nil {
		return err
	}
	state := status["GENERAL.STATE"]
	if state == "" {
		state = status["STATE"]
	}
	if state == "disconnected" || state == "unavailable" {
		return nil // Already disconnected, nothing to do
	}
	_, err = execNmcli("device", "disconnect", interfaceName)
	return err
}

func ConnectDevice(interfaceName string) error {
	connectionName, err := getConnectionByInterface(interfaceName)
	if err != nil {
		// No saved connection found, try to connect directly to device
		_, err = execNmcli("device", "connect", interfaceName)
		if err != nil {
			return err
		}
		return nil
	}
	// Found saved connection, bring it up
	_, err = execNmcli("connection", "up", "id", connectionName)
	return err
}

func DeleteConnection(connectionName string) error {
	_, err := execNmcli("connection", "delete", "id", connectionName)
	return err
}

func CreateWiFiConnection(name string, details WiFiConnectionDetails) error {
	args := []string{"connection", "add", "type", "wifi", "con-name", name}

	if details.SSID != "" {
		args = append(args, "wifi.ssid", details.SSID)
	}

	if details.Password != "" {
		args = append(args, "wifi-sec.key-mgmt", "wpa-psk")
		args = append(args, "wifi-sec.psk", details.Password)
	} else {
		args = append(args, "wifi-sec.key-mgmt", "wpa-none")
	}

	_, err := execNmcli(args...)
	if err != nil {
		return err
	}

	if details.IPAddress != "" {
		ip, _, err := net.ParseCIDR(details.IPAddress)
		if err == nil {
			gateway := details.Gateway
			if gateway == "" {
				ipParts := strings.Split(ip.String(), ".")
				if len(ipParts) == 4 {
					gateway = fmt.Sprintf("%s.%s.%s.1", ipParts[0], ipParts[1], ipParts[2])
				}
			}

			modArgs := []string{"connection", "modify", name, "ipv4.method", "manual"}
			modArgs = append(modArgs, "ipv4.addresses", details.IPAddress)
			if gateway != "" {
				modArgs = append(modArgs, "ipv4.gateway", gateway)
			}
			_, err = execNmcli(modArgs...)
			if err != nil {
				return err
			}

			// Set DNS if provided
			if details.DNS != "" {
				dnsArgs := []string{"connection", "modify", name, "ipv4.dns", details.DNS}
				_, err = execNmcli(dnsArgs...)
				if err != nil {
					return err
				}
			}
		}
	} else {
		// Use DHCP by default
		_, err = execNmcli("connection", "modify", name, "ipv4.method", "auto")
		if err != nil {
			return err
		}
	}

	// Set autoconnect
	autoconnect := "no"
	if details.AutoConnect {
		autoconnect = "yes"
	}
	_, err = execNmcli("connection", "modify", name, "connection.autoconnect", autoconnect)

	return err
}

func CreateEthernetConnection(name string, details EthernetConnectionDetails) error {
	args := []string{"connection", "add", "type", "ethernet", "con-name", name}

	_, err := execNmcli(args...)
	if err != nil {
		return err
	}

	if details.IPAddress != "" {
		ip, _, err := net.ParseCIDR(details.IPAddress)
		if err == nil {
			gateway := details.Gateway
			if gateway == "" {
				ipParts := strings.Split(ip.String(), ".")
				if len(ipParts) == 4 {
					gateway = fmt.Sprintf("%s.%s.%s.1", ipParts[0], ipParts[1], ipParts[2])
				}
			}

			modArgs := []string{"connection", "modify", name, "ipv4.method", "manual"}
			modArgs = append(modArgs, "ipv4.addresses", details.IPAddress)
			if gateway != "" {
				modArgs = append(modArgs, "ipv4.gateway", gateway)
			}
			_, err = execNmcli(modArgs...)
			if err != nil {
				return err
			}

			if details.DNS != "" {
				dnsArgs := []string{"connection", "modify", name, "ipv4.dns", details.DNS}
				_, err = execNmcli(dnsArgs...)
				if err != nil {
					return err
				}
			}
		}
	} else {
		_, err = execNmcli("connection", "modify", name, "ipv4.method", "auto")
		if err != nil {
			return err
		}
	}

	autoconnect := "no"
	if details.AutoConnect {
		autoconnect = "yes"
	}
	_, err = execNmcli("connection", "modify", name, "connection.autoconnect", autoconnect)

	return err
}

func ModifyWiFiConnection(name string, details WiFiConnectionDetails) error {
	if details.Password != "" {
		_, err := execNmcli("connection", "modify", name, "wifi-sec.psk", details.Password)
		if err != nil {
			return err
		}
	}

	if details.IPAddress != "" {
		_, err := execNmcli("connection", "modify", name, "ipv4.method", "manual", "ipv4.addresses", details.IPAddress)
		if err != nil {
			return err
		}
		if details.Gateway != "" {
			_, err = execNmcli("connection", "modify", name, "ipv4.gateway", details.Gateway)
			if err != nil {
				return err
			}
		}
		if details.DNS != "" {
			_, err = execNmcli("connection", "modify", name, "ipv4.dns", details.DNS)
			if err != nil {
				return err
			}
		}
	} else {
		_, err := execNmcli("connection", "modify", name, "ipv4.method", "auto")
		if err != nil {
			return err
		}
	}

	autoconnect := "no"
	if details.AutoConnect {
		autoconnect = "yes"
	}
	_, err := execNmcli("connection", "modify", name, "connection.autoconnect", autoconnect)
	return err
}

func ModifyEthernetConnection(name string, details EthernetConnectionDetails) error {
	if details.IPAddress != "" {
		_, err := execNmcli("connection", "modify", name, "ipv4.method", "manual", "ipv4.addresses", details.IPAddress)
		if err != nil {
			return err
		}
		if details.Gateway != "" {
			_, err = execNmcli("connection", "modify", name, "ipv4.gateway", details.Gateway)
			if err != nil {
				return err
			}
		}
		if details.DNS != "" {
			_, err = execNmcli("connection", "modify", name, "ipv4.dns", details.DNS)
			if err != nil {
				return err
			}
		}
	} else {
		_, err := execNmcli("connection", "modify", name, "ipv4.method", "auto")
		if err != nil {
			return err
		}
	}

	autoconnect := "no"
	if details.AutoConnect {
		autoconnect = "yes"
	}
	_, err := execNmcli("connection", "modify", name, "connection.autoconnect", autoconnect)
	return err
}

func UpConnection(connectionName string) error {
	_, err := execNmcli("connection", "up", "id", connectionName)
	return err
}

func DownConnection(connectionName string) error {
	_, err := execNmcli("connection", "down", "id", connectionName)
	return err
}

func GetDeviceStatus(deviceName string) (map[string]string, error) {
	output, err := execNmcli("-t", "device", "show", deviceName)
	if err != nil {
		return nil, err
	}

	status := make(map[string]string)
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		fields := strings.SplitN(line, ":", 2)
		if len(fields) == 2 {
			status[fields[0]] = fields[1]
		}
	}

	return status, nil
}

func WiFiEnabled() (bool, error) {
	output, err := execNmcli("radio", "wifi")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(output) == "enabled", nil
}

func SetWiFiEnabled(enabled bool) error {
	state := "off"
	if enabled {
		state = "on"
	}
	_, err := execNmcli("radio", "wifi", state)
	return err
}

func ParseSignalBars(bars string) int {
	re := regexp.MustCompile(`█*`)
	matches := re.FindAllString(bars, -1)
	return len(matches) * 25
}

func DeviceJSON() (string, error) {
	devices, err := ListDevices()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(devices)
	return string(data), err
}

func WiFiNetworksJSON(interfaceName string) (string, error) {
	networks, err := ListWiFiNetworks(interfaceName)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(networks)
	return string(data), err
}

func ConnectionsJSON() (string, error) {
	connections, err := ListConnections()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(connections)
	return string(data), err
}

type Route struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Genmask     string `json:"genmask"`
	Metric      string `json:"metric,omitempty"`
	Interface   string `json:"interface,omitempty"`
}

func ListRoutes() ([]Route, error) {
	cmd := exec.Command("ip", "route", "show")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var routes []Route
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			route := Route{
				Destination: fields[0],
				Gateway:     "unknown",
				Interface:   "unknown",
			}
			for i, f := range fields {
				if f == "via" && i+1 < len(fields) {
					route.Gateway = fields[i+1]
				}
				if f == "dev" && i+1 < len(fields) {
					route.Interface = fields[i+1]
				}
				if f == "metric" && i+1 < len(fields) {
					route.Metric = fields[i+1]
				}
			}
			if route.Destination == "default" {
				route.Destination = "0.0.0.0/0"
			}
			routes = append(routes, route)
		}
	}

	return routes, nil
}

func GetDeviceRoutes(deviceName string) ([]Route, error) {
	output, err := execNmcli("-t", "-f", "IPv4.ROUTE-DESTINATION,IPv4.GATEWAY,IPv4.ROUTE-METRIC", "device", "show", deviceName)
	if err != nil {
		return nil, err
	}

	var routes []Route
	lines := strings.Split(strings.TrimSpace(output), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}
		fields := strings.Split(line, ":")
		if len(fields) >= 2 && fields[0] != "" {
			routes = append(routes, Route{
				Destination: fields[0],
				Gateway:     fields[1],
				Metric:      fields[2],
				Interface:   deviceName,
			})
		}
	}

	return routes, nil
}

func AddRoute(interfaceName, destination, gateway, metric string) error {
	if destination == "" {
		return fmt.Errorf("destination is required")
	}

	// 1. Add route immediately using ip command
	args := []string{"route", "add", destination}
	if gateway != "" {
		args = append(args, "via", gateway)
	}
	if metric != "" {
		args = append(args, "metric", metric)
	}
	if interfaceName != "" {
		args = append(args, "dev", interfaceName)
	}

	cmd := exec.Command("ip", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip route add failed: %s, output: %s", err, string(output))
	}

	connectionName, err := getConnectionByInterface(interfaceName)
	if err != nil {
		// Route added but can't be persisted without a saved connection
		return nil
	}

	routeStr := destination
	if gateway != "" {
		routeStr = destination + " " + gateway
	}
	if metric != "" {
		routeStr = routeStr + " " + metric
	}

	_, err = execNmcli("connection", "modify", connectionName, "+ipv4.routes", routeStr)
	if err != nil {
		return fmt.Errorf("route added but failed to persist: %v", err)
	}

	return nil
}

func getConnectionByInterface(interfaceName string) (string, error) {
	output, err := execNmcli("-t", "-f", "NAME,DEVICE", "connection", "show")
	if err != nil {
		return "", err
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		fields := strings.Split(line, ":")
		if len(fields) >= 2 && fields[1] == interfaceName {
			return fields[0], nil
		}
	}

	return "", fmt.Errorf("no connection found for interface %s", interfaceName)
}

func DeleteRoute(connectionName, destination string) error {
	var args []string
	if destination == "0.0.0.0/0" || destination == "default" {
		args = []string{"route", "del", "default"}
	} else {
		args = []string{"route", "del", destination}
	}
	if connectionName != "" && connectionName != "unknown" {
		args = append(args, "dev", connectionName)
	}
	cmd := exec.Command("ip", args...)
	return cmd.Run()
}
