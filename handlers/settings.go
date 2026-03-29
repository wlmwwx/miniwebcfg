package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"miniwebcfg/config"
	"miniwebcfg/middleware"
)

const apnFilePath = "/root/calltest/app/current/.env"

type Settings struct {
	HTTPUser string `json:"http_user"`
	HTTPPass string `json:"-"`
	Port     string `json:"port"`
	BindAddr string `json:"bind_addr"`
}

func GetSettings(c *gin.Context) {
	cfg := config.Get()
	respondSuccess(c, Settings{
		HTTPUser: cfg.HTTPUser,
		Port:     cfg.Port,
		BindAddr: cfg.BindAddr,
	})
}

type UpdateSettingsRequest struct {
	HTTPUser string `json:"http_user"`
	HTTPPass string `json:"http_pass"`
	Port     string `json:"port"`
	BindAddr string `json:"bind_addr"`
}

func UpdateSettings(c *gin.Context) {
	var req UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	cfg := config.Get()

	if req.HTTPUser != "" {
		cfg.HTTPUser = req.HTTPUser
	}
	if req.HTTPPass != "" {
		cfg.HTTPPass = req.HTTPPass
		middleware.SetAuth(cfg.HTTPUser, req.HTTPPass)
	}
	if req.Port != "" {
		cfg.Port = req.Port
	}
	if req.BindAddr != "" {
		cfg.BindAddr = req.BindAddr
	}

	if err := config.Save(); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(c, gin.H{"message": "Settings updated. Some changes require restart."})
}

// GetAPN retrieves APN list from .env file
func GetAPN(c *gin.Context) {
	apnList, err := readAPNFromFile()
	if err != nil {
		if os.IsNotExist(err) {
			respondSuccess(c, gin.H{"apn_list": ""})
			return
		}
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{"apn_list": apnList})
}

type UpdateAPNRequest struct {
	APNList string `json:"apn_list"`
}

// UpdateAPN saves APN list to .env file
func UpdateAPN(c *gin.Context) {
	var req UpdateAPNRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := writeAPNToFile(req.APNList); err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(c, gin.H{"message": "APN updated successfully"})
}

func readAPNFromFile() (string, error) {
	data, err := os.ReadFile(apnFilePath)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "APN_LIST=") {
			value := strings.TrimPrefix(line, "APN_LIST=")
			value = strings.Trim(value, "\"")
			value = strings.Trim(value, "'")
			return value, nil
		}
	}

	return "", nil
}

func writeAPNToFile(apnList string) error {
	var lines []string
	var found bool

	data, err := os.ReadFile(apnFilePath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	if len(data) > 0 {
		existingLines := strings.Split(string(data), "\n")
		for _, line := range existingLines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				lines = append(lines, line)
				continue
			}
			if strings.HasPrefix(trimmed, "APN_LIST=") {
				lines = append(lines, "APN_LIST="+apnList)
				found = true
			} else {
				lines = append(lines, line)
			}
		}
	}

	if !found {
		lines = append(lines, "APN_LIST="+apnList)
	}

	dir := "/root/calltest/app/current"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	content := strings.Join(lines, "\n")
	if err := os.WriteFile(apnFilePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
