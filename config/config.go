package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Config struct {
	HTTPUser string `json:"http_user"`
	HTTPPass string `json:"http_pass"`
	Port     string `json:"port"`
	BindAddr string `json:"bind_addr"`
	APNList  string `json:"apn_list"`
}

var (
	cfg  *Config
	once sync.Once
	path string
)

func Load(configPath string) (*Config, error) {
	var err error
	once.Do(func() {
		path = configPath
		cfg = &Config{
			HTTPUser: "admin",
			HTTPPass: "admin",
			Port:     "8080",
			BindAddr: "0.0.0.0",
		}

		data, readErr := os.ReadFile(configPath)
		if readErr != nil {
			if !os.IsNotExist(readErr) {
				err = readErr
			}
			return
		}

		if len(data) > 0 {
			if jsonErr := json.Unmarshal(data, cfg); jsonErr != nil {
				err = jsonErr
			}
		}
	})

	return cfg, err
}

func Reload() error {
	if path == "" {
		return fmt.Errorf("config not loaded")
	}

	cfg = &Config{
		HTTPUser: "admin",
		HTTPPass: "admin",
		Port:     "8080",
		BindAddr: "0.0.0.0",
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	if len(data) > 0 {
		return json.Unmarshal(data, cfg)
	}

	return nil
}

func Save() error {
	if path == "" {
		return fmt.Errorf("config not loaded")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func Get() *Config {
	return cfg
}

func SetUser(username, password string) {
	cfg.HTTPUser = username
	cfg.HTTPPass = password
}

func SetPort(port string) {
	cfg.Port = port
}

func SetBindAddr(addr string) {
	cfg.BindAddr = addr
}
