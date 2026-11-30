package logging

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func preserveGinState(t *testing.T) {
	t.Helper()

	previousDebugPrint := gin.DebugPrintFunc
	previousErrorWriter := gin.DefaultErrorWriter
	previousMode := gin.Mode()
	t.Cleanup(func() {
		gin.DebugPrintFunc = previousDebugPrint
		gin.DefaultErrorWriter = previousErrorWriter
		gin.SetMode(previousMode)
	})
}

func TestGinLoggerFormat(t *testing.T) {
	preserveGinState(t)
	buf := captureOutput(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(GinLogger())
	r.GET("/api/status", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	pattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - INFO  - GIN  - \[gin\.go:\d+\] \[200\] \[ *[^]]+\] \[ +127\.0\.0\.1\] \[    GET\] /api/status\n$`)
	if !pattern.MatchString(buf.String()) {
		t.Fatalf("unexpected Gin log format:\n%s", buf.String())
	}
}

func TestGinLoggerRedactsSensitiveQuery(t *testing.T) {
	preserveGinState(t)
	buf := captureOutput(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(GinLogger())
	r.GET("/api/status", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/status?access_token=secret-token&sort=asc&api-key=hidden-api-key&passphrase=hidden-passphrase&jwt=hidden-jwt&private_key=hidden-private-key&page=2",
		nil,
	)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	got := buf.String()
	for _, secret := range []string{
		"secret-token",
		"hidden-api-key",
		"hidden-passphrase",
		"hidden-jwt",
		"hidden-private-key",
	} {
		if strings.Contains(got, secret) {
			t.Fatalf("sensitive query value %q was logged:\n%s", secret, got)
		}
	}
	wantQuery := "access_token=REDACTED&sort=asc&api-key=REDACTED&passphrase=REDACTED&jwt=REDACTED&private_key=REDACTED&page=2"
	if !strings.Contains(got, wantQuery) {
		t.Fatalf("query was not sanitized as expected:\n%s", got)
	}
}

func TestSanitizeRawQuery(t *testing.T) {
	got := sanitizeRawQuery("sort=asc&refresh-token=secret&page=2&session[]=abc&visible=true")
	want := "sort=asc&refresh-token=REDACTED&page=2&session[]=REDACTED&visible=true"
	if got != want {
		t.Fatalf("sanitizeRawQuery() = %q, want %q", got, want)
	}
}

func TestSanitizeRawQueryExtendedSensitiveKeys(t *testing.T) {
	got := sanitizeRawQuery("password_confirmation=hidden&user[password]=hidden&oauth_verifier=hidden&access_key_id=hidden&sort=asc")
	want := "password_confirmation=REDACTED&user[password]=REDACTED&oauth_verifier=REDACTED&access_key_id=REDACTED&sort=asc"
	if got != want {
		t.Fatalf("sanitizeRawQuery() = %q, want %q", got, want)
	}
}

func TestSensitiveQueryKeys(t *testing.T) {
	sensitive := []string{
		"password", "user_password", "passwd", "passphrase", "x-passphrase",
		"pwd", "db_pass", "db_pwd", "key", "api-key", "api_key_id", "access_key", "access_key_id",
		"client_key", "private_key", "signing_key", "master_key",
		"encryption-key", "client_secret", "secret_key", "token", "id_token",
		"jwt", "x-jwt", "authorization", "x-signature", "x-sig", "session[]",
		"PHPSESSID", "JSESSIONID", "cookie", "credential", "credentials",
		"otp", "pin", "sid", "password_confirmation", "user[password]",
		"oauth_verifier", "code_verifier", "clientSecret", "oauth",
	}
	for _, key := range sensitive {
		if !isSensitiveQueryKey(key) {
			t.Errorf("isSensitiveQueryKey(%q) = false, want true", key)
		}
	}

	nonSensitive := []string{"sort", "page", "visible", "keyword", "monkey", "postcode", "zipcode", "compass", "public_key", "author"}
	for _, key := range nonSensitive {
		if isSensitiveQueryKey(key) {
			t.Errorf("isSensitiveQueryKey(%q) = true, want false", key)
		}
	}
}

func TestGinLoggerPrivateErrorsStayOnOneLine(t *testing.T) {
	preserveGinState(t)
	buf := captureOutput(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(GinLogger())
	r.GET("/api/status", func(c *gin.Context) {
		_ = c.Error(errors.New("first\nsecond\tthird"))
	})

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	r.ServeHTTP(httptest.NewRecorder(), req)

	got := buf.String()
	if strings.Count(got, "\n") != 1 {
		t.Fatalf("access record must stay one line: %q", got)
	}
	if !strings.Contains(got, "first second third") {
		t.Fatalf("private error was not flattened:\n%s", got)
	}
}

func TestConfigureGinDebugOutputStaysOnOneLine(t *testing.T) {
	preserveGinState(t)
	buf := captureOutput(t)
	gin.SetMode(gin.DebugMode)
	ConfigureGin()

	_ = gin.New()

	got := buf.String()
	if got == "" {
		t.Fatal("expected Gin debug output")
	}
	if strings.Count(got, "\n") != 1 {
		t.Fatalf("Gin debug record must stay one line: %q", got)
	}
	pattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - INFO  - GIN  - \[gin\.go:\d+\] \[WARNING\] Running in "debug" mode`)
	if !pattern.MatchString(got) {
		t.Fatalf("unexpected Gin debug record: %q", got)
	}
}

func TestConfigureGinErrorWriterUsesAdapterCaller(t *testing.T) {
	preserveGinState(t)
	buf := captureOutput(t)
	gin.SetMode(gin.DebugMode)
	ConfigureGin()

	r := gin.New()
	if err := r.Run("bad address"); err == nil {
		t.Fatal("expected Run to fail for an invalid address")
	}

	pattern := regexp.MustCompile(`(?m)^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - ERROR - GIN  - \[(debug|gin)\.go:\d+\] \[GIN-debug\] \[ERROR\]`)
	if !pattern.MatchString(buf.String()) {
		t.Fatalf("Gin error record did not preserve an adapter caller:\n%s", buf.String())
	}
}

func TestGinRecoveryFlattensPanicMessage(t *testing.T) {
	preserveGinState(t)
	buf := captureOutput(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(GinRecovery())
	r.GET("/panic", func(*gin.Context) {
		panic("boom\nFORGED\tline")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status: %d", w.Code)
	}

	got := buf.String()
	pattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - ERROR - GIN  - \[gin\.go:\d+\] panic recovered: boom FORGED line\ngoroutine \d+ \[running\]:\n`)
	if !pattern.MatchString(got) {
		t.Fatalf("panic message was not flattened before the stack:\n%s", got)
	}
	if strings.Contains(got, "\nFORGED") {
		t.Fatalf("panic message injected an unprefixed line:\n%s", got)
	}
}

func TestGinRecoveryHasNoBuiltInDuplicate(t *testing.T) {
	preserveGinState(t)
	var defaultError bytes.Buffer
	gin.DefaultErrorWriter = &defaultError
	buf := captureOutput(t)
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(GinLogger(), GinRecovery())
	r.GET("/panic", func(*gin.Context) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status: %d", w.Code)
	}
	if defaultError.Len() != 0 {
		t.Fatalf("Gin built-in recovery output was not suppressed: %q", defaultError.String())
	}

	got := buf.String()
	if count := strings.Count(got, "panic recovered: boom"); count != 1 {
		t.Fatalf("panic was logged %d times, want 1:\n%s", count, got)
	}
	if count := strings.Count(got, " - ERROR - GIN  - ["); count != 1 {
		t.Fatalf("got %d panic records, want 1:\n%s", count, got)
	}
	if count := strings.Count(got, " - INFO  - GIN  - ["); count != 1 {
		t.Fatalf("got %d access records, want 1:\n%s", count, got)
	}
	if !strings.Contains(got, "[500]") {
		t.Fatalf("panic access record did not preserve status 500:\n%s", got)
	}

	pattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} - ERROR - GIN  - \[gin\.go:\d+\] panic recovered: boom\n`)
	if !pattern.MatchString(got) {
		t.Fatalf("unexpected Gin recovery log format:\n%s", got)
	}
}
