package publicrouter

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/BloomHealthApp/bloom-health-service/assets"
)

var termsPage = sync.OnceValue(func() string { return renderPolicyPage(assets.Terms) })

// HandleGetTerms is GET /terms: the public terms of use and community rules.
func HandleGetTerms(c *gin.Context) {
	h := c.Writer.Header()
	h.Set("Content-Security-Policy", privacyCSP)
	h.Set("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(termsPage()))
}
