package users

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRequireAuthAndRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := strings.Repeat("s", 32)
	module, err := New(nil, Config{JWTSecret: secret, AccessTTL: time.Minute, RefreshTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}

	ok := func(c *gin.Context) { c.String(http.StatusOK, "%d", c.GetInt(userIDKey)) }
	router := gin.New()
	router.GET("/private", module.RequireAuth(), ok)
	router.GET("/admin", module.RequireAuth(), module.RequireRole(RoleAdmin), ok)
	router.GET("/forgot-auth", module.RequireRole(RoleAdmin), ok)

	bearer := func(role Role) string {
		token, err := signAccessToken(User{ID: 7, Role: role}, secret, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + token
	}

	for name, test := range map[string]struct {
		path, header string
		want         int
	}{
		"no header":                {"/private", "", http.StatusUnauthorized},
		"bad token":                {"/private", "Bearer abc", http.StatusUnauthorized},
		"token without Bearer":     {"/private", strings.TrimPrefix(bearer(RoleCustomer), "Bearer "), http.StatusUnauthorized},
		"any signed in user":       {"/private", bearer(RoleCustomer), http.StatusOK},
		"customer on admin route":  {"/admin", bearer(RoleCustomer), http.StatusForbidden},
		"assistant on admin route": {"/admin", bearer(RoleAssistant), http.StatusForbidden},
		"admin on admin route":     {"/admin", bearer(RoleAdmin), http.StatusOK},
		"role check without auth":  {"/forgot-auth", bearer(RoleAdmin), http.StatusForbidden},
	} {
		request := httptest.NewRequest(http.MethodGet, test.path, nil)
		request.Header.Set("Authorization", test.header)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)

		if recorder.Code != test.want {
			t.Errorf("%s: got status %d, want %d", name, recorder.Code, test.want)
		}
		// A rejected request must not reach the handler.
		if test.want == http.StatusOK && recorder.Body.String() != "7" {
			t.Errorf("%s: the handler saw user %q, want 7", name, recorder.Body.String())
		}
		if test.want != http.StatusOK && !strings.HasPrefix(recorder.Body.String(), `{"error"`) {
			t.Errorf("%s: unexpected body: %s", name, recorder.Body.String())
		}
	}
}
