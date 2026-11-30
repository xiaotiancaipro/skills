package logging

import (
	"fmt"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var sensitiveQueryKeySeparators = strings.NewReplacer("_", "", "-", "", ".", "")

var sensitiveQueryKeySuffixes = []string{
	"password", "passwd", "passphrase", "passcode", "passkey",
	"token", "jwt", "bearer", "apikey", "accesskey", "clientkey",
	"privatekey", "secretkey", "encryptionkey", "secret", "credential",
	"credentials", "session", "sessionid", "sessid", "cookie",
	"auth", "authorization", "signature", "sig",
}

// ConfigureGin routes Gin's internal debug output through the shared log format.
func ConfigureGin() {
	gin.DebugPrintFunc = func(format string, values ...any) {
		logf(levelInfo, moduleGin, 1, strings.TrimRight(format, "\r\n"), values...)
	}
	gin.DefaultErrorWriter = moduleWriter{module: moduleGin, level: levelError}
}

// GinRecovery records panics in the shared log format and returns HTTP 500.
func GinRecovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		writeMultilineAt(
			levelError,
			moduleGin,
			callerLocation(0),
			fmt.Sprintf("panic recovered: %v\n%s", recovered, strings.TrimSpace(string(debug.Stack()))),
		)
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}

// GinLogger records one access log per request in the shared application format.
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := sanitizeRawQuery(c.Request.URL.RawQuery)

		c.Next()

		if rawQuery != "" {
			path += "?" + rawQuery
		}

		message := fmt.Sprintf(
			"[%3d] [%9s] [%15s] [%7s] %s",
			c.Writer.Status(),
			formatLatency(time.Since(start)),
			c.ClientIP(),
			c.Request.Method,
			path,
		)
		if errors := c.Errors.ByType(gin.ErrorTypePrivate).String(); errors != "" {
			message += " - " + errors
		}
		logf(levelInfo, moduleGin, 1, "%s", message)
	}
}

func formatLatency(latency time.Duration) string {
	switch {
	case latency > time.Minute:
		latency = latency.Truncate(10 * time.Second)
	case latency > time.Second:
		latency = latency.Truncate(10 * time.Millisecond)
	case latency > time.Millisecond:
		latency = latency.Truncate(10 * time.Microsecond)
	}
	return latency.String()
}

func sanitizeRawQuery(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}

	parts := strings.Split(rawQuery, "&")
	for i, part := range parts {
		rawKey, _, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		key, err := url.QueryUnescape(rawKey)
		if err != nil {
			key = rawKey
		}
		if isSensitiveQueryKey(key) {
			parts[i] = rawKey + "=REDACTED"
		}
	}
	return strings.Join(parts, "&")
}

func isSensitiveQueryKey(key string) bool {
	compact := strings.ToLower(strings.TrimSpace(key))
	compact = sensitiveQueryKeySeparators.Replace(compact)
	compact = strings.TrimSuffix(compact, "[]")
	if compact == "" {
		return false
	}

	switch compact {
	case "pwd", "key", "sid", "code", "authcode", "otp", "pin":
		return true
	}

	for _, suffix := range sensitiveQueryKeySuffixes {
		if strings.HasSuffix(compact, suffix) {
			return true
		}
	}

	return false
}
