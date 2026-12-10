package app

import (
	_ "embed"
	"mime"
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
)

//go:embed homepage.html
var homepageHTML []byte

//go:embed homepage.css
var homepageCSS []byte

//go:embed homepage.js
var homepageJS []byte

func RegisterHomepage(r gin.IRoutes, reason gin.HandlerFunc) {
	r.GET("/", func(c *gin.Context) {
		c.Writer.Header().Add("Vary", "Accept")
		if !prefersHTML(c.Request.Header.Values("Accept")) {
			reason(c)
			return
		}

		c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; style-src 'self'; script-src 'self'; connect-src 'self'")
		c.Data(http.StatusOK, "text/html; charset=utf-8", homepageHTML)
	})
	r.GET("/homepage.css", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/css; charset=utf-8", homepageCSS)
	})
	r.GET("/homepage.js", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/javascript; charset=utf-8", homepageJS)
	})
}

// a media parameter may contain a quoted comma.
var acceptRange = regexp.MustCompile(`(?:[^",]|"(?:[^"\\]|\\.)*")+`)

func prefersHTML(headers []string) bool {
	var html, json, application, wildcard float64 = 0, -1, -1, 0
	for _, header := range headers {
		for _, part := range acceptRange.FindAllString(header, -1) {
			mediaType, params, err := mime.ParseMediaType(part)
			if err != nil {
				continue
			}

			quality := 1.0
			if value, ok := params["q"]; ok {
				quality, err = strconv.ParseFloat(value, 64)
				if err != nil || !(quality >= 0 && quality <= 1) {
					continue
				}
			}

			switch mediaType {
			case "text/html":
				html = max(html, quality)
			case "application/json":
				json = max(json, quality)
			case "application/*":
				application = max(application, quality)
			case "*/*":
				wildcard = max(wildcard, quality)
			}
		}
	}

	if json >= 0 {
		return html > json
	}
	if application >= 0 {
		return html > application
	}
	return html > wildcard
}
