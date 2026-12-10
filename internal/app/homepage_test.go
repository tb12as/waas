package app

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/tb12as/why-as-a-service/internal/middleware"
)

func TestHomepageNegotiation(t *testing.T) {
	router := gin.New()
	router.Use(middleware.SecurityHeaders(), middleware.CORS("example.com"))
	RegisterHomepage(router, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": gin.H{"reason": "A test reason."}})
	})

	tests := []struct {
		name   string
		accept []string
		html   bool
	}{
		{name: "no accept"},
		{name: "curl", accept: []string{"*/*"}},
		{name: "text wildcard", accept: []string{"text/*"}},
		{name: "json client", accept: []string{"application/json"}},
		{name: "explicit html", accept: []string{"TEXT/HTML"}, html: true},
		{name: "browser", accept: []string{"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"}, html: true},
		{name: "json weighted higher", accept: []string{"text/html;q=0.2,application/json;q=0.8"}},
		{name: "html weighted higher", accept: []string{"application/json;q=0.2,text/html;q=0.8"}, html: true},
		{name: "tie", accept: []string{"text/html,application/json"}},
		{name: "html refused", accept: []string{"text/html;q=0,*/*;q=0.1"}},
		{name: "specific json overrides wildcard", accept: []string{"*/*,application/*;q=0.8,application/json;q=0,text/html;q=0.5"}, html: true},
		{name: "application wildcard preferred", accept: []string{"*/*;q=0.1,application/*;q=0.8,text/html;q=0.5"}},
		{name: "multiple headers", accept: []string{"text/html", "application/json;q=0.9"}, html: true},
		{name: "quoted parameter", accept: []string{`text/plain; note="a,text/html,b",application/json;q=0.5`}},
		{name: "invalid quality", accept: []string{"text/html;q=2"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Origin", "https://site.example.com")
			for _, value := range test.accept {
				req.Header.Add("Accept", value)
			}
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)

			if res.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", res.Code)
			}
			if vary := res.Header().Values("Vary"); !reflect.DeepEqual(vary, []string{"Origin", "Accept"}) {
				t.Errorf("Vary = %v, want Origin and Accept", vary)
			}

			contentType := res.Header().Get("Content-Type")
			policy := res.Header().Get("Content-Security-Policy")
			if test.html {
				if !strings.HasPrefix(contentType, "text/html") || !strings.Contains(res.Body.String(), "<h1 id=\"title\">Why as a Service</h1>") {
					t.Error("expected the HTML homepage")
				}
				if !strings.Contains(policy, "script-src 'self'; connect-src 'self'") {
					t.Errorf("homepage CSP = %q, want same-origin script and fetch", policy)
				}
				return
			}
			if !strings.HasPrefix(contentType, "application/json") || !strings.Contains(res.Body.String(), "A test reason.") {
				t.Error("expected the reason handler to return JSON")
			}
			if policy != "default-src 'none'; frame-ancestors 'none'" {
				t.Errorf("API CSP = %q, want the original policy", policy)
			}
		})
	}
}
