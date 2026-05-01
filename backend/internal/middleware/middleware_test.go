package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockSessionValidator struct {
	validateFunc func(sessionID string) (int, bool)
}

func (m *mockSessionValidator) ValidateSession(sessionID string) (int, bool) {
	return m.validateFunc(sessionID)
}

func TestAuthMiddleware(t *testing.T) {
	sv := &mockSessionValidator{
		validateFunc: func(sessionID string) (int, bool) {
			if sessionID == "valid-token" {
				return 1, true
			}
			return 0, false
		},
	}

	middleware := AuthMiddlewareFactory(sv)
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := GetUserID(r.Context())
		if !ok || userID != 1 {
			t.Errorf("expected user ID 1 in context, got %d", userID)
		}
		w.WriteHeader(http.StatusOK)
	})

	handlerToTest := middleware(nextHandler)

	t.Run("Valid token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.AddCookie(&http.Cookie{Name: "session_token", Value: "valid-token"})
		rr := httptest.NewRecorder()
		handlerToTest.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Invalid token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.AddCookie(&http.Cookie{Name: "session_token", Value: "invalid-token"})
		rr := httptest.NewRecorder()
		handlerToTest.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", rr.Code)
		}
	})

	t.Run("Missing cookie", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		handlerToTest.ServeHTTP(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", rr.Code)
		}
	})
}

func TestRequestLoggerMiddleware(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handlerToTest := RequestLoggerMiddleware(nextHandler)

	req := httptest.NewRequest("GET", "/test-path", nil)
	rr := httptest.NewRecorder()
	handlerToTest.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}
