package middleware

import (
	"crypto/subtle"
	"net/http"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
)

var (
	username  string
	password  string
	authMutex sync.RWMutex
)

func SetAuth(user, pass string) {
	authMutex.Lock()
	username = user
	password = pass
	authMutex.Unlock()
}

func GetAuth() (string, string) {
	authMutex.RLock()
	defer authMutex.RUnlock()
	return username, password
}

func BasicAuth() gin.HandlerFunc {
	authMutex.RLock()
	user := username
	pass := password
	authMutex.RUnlock()

	if user == "" {
		user = getEnv("HTTP_USER", "admin")
	}
	if pass == "" {
		pass = getEnv("HTTP_PASS", "admin")
	}

	return func(c *gin.Context) {
		u, p, hasAuth := c.Request.BasicAuth()

		if !hasAuth {
			c.Header("WWW-Authenticate", `Basic realm="Restricted"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if subtle.ConstantTimeCompare([]byte(u), []byte(user)) != 1 ||
			subtle.ConstantTimeCompare([]byte(p), []byte(pass)) != 1 {
			c.Header("WWW-Authenticate", `Basic realm="Restricted"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Next()
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
