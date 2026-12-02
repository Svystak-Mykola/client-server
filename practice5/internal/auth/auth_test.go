package auth

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "test-secret-at-least-thirty-two-bytes"
	token, err := Issue(7, secret)
	if err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.GET("/private", Middleware(secret), func(c *gin.Context) {
		if c.MustGet("userID") != uint(7) {
			t.Error("wrong user ID")
		}
		c.Status(200)
	})
	for _, tc := range []struct {
		header string
		status int
	}{{"", 401}, {"Bearer invalid", 401}, {"Bearer " + token, 200}} {
		req := httptest.NewRequest("GET", "/private", nil)
		req.Header.Set("Authorization", tc.header)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("got %d, expected %d", w.Code, tc.status)
		}
	}
}
