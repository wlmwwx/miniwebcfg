package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"miniwebcfg/config"
	"miniwebcfg/middleware"
)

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
