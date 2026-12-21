package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"instant/internal/session"

	"github.com/gin-gonic/gin"
)

type mockService struct{ Service }

func (mockService) VerifyCode(ctx context.Context, email, code, username string) (*User, error) {
	return &User{ID: "user-1", Email: email, Username: username}, nil
}

type mockSessionManager struct{ session.Manager }

func (mockSessionManager) Create(ctx context.Context, userID, email string, maxAge int) (string, error) {
	return "session-1", nil
}

func TestVerifyCode_SessionCookieSameSite(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/verify-code", NewHandler(mockService{}, mockSessionManager{}).VerifyCode)

	body := `{"email":"user@example.com","code":"123456","username":"user1"}`
	req := httptest.NewRequest(http.MethodPost, "/verify-code", strings.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "session_id" || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Errorf("expected session_id cookie with SameSite=Strict, got %v", w.Header().Values("Set-Cookie"))
	}
}
