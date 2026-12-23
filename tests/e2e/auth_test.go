package e2e

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Mohand-Hatem/ghafwa/tests/testdb"
)

type session struct {
	AccessToken string `json:"access_token"`
	cookie      *http.Cookie
}

func TestAuthenticationFlow(t *testing.T) {
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database handle: %v", err)
	}
	gin.SetMode(gin.TestMode)
	router := newRouter(t, db, sqlDB, slog.New(slog.DiscardHandler))

	post := func(path, body string, want int, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+path, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("%s: got status %d, want %d: %s", path, recorder.Code, want, recorder.Body)
		}
		return recorder
	}
	refreshCookie := func(recorder *httptest.ResponseRecorder) *http.Cookie {
		t.Helper()
		for _, cookie := range recorder.Result().Cookies() {
			if cookie.Name == "refresh_token" {
				return cookie
			}
		}
		t.Fatalf("no refresh cookie: %v", recorder.Header())
		return nil
	}
	signedIn := func(recorder *httptest.ResponseRecorder) session {
		t.Helper()
		var s session
		decode(t, recorder, &s)
		s.cookie = refreshCookie(recorder)
		if s.AccessToken == "" || s.cookie.Value == "" {
			t.Fatalf("tokens missing: %s", recorder.Body)
		}
		if strings.Contains(recorder.Body.String(), s.cookie.Value) {
			t.Fatal("the refresh token is in the response body, where page scripts can read it")
		}
		return s
	}
	refresh := func(s session, want int) *httptest.ResponseRecorder {
		t.Helper()
		return post("refresh", "", want, s.cookie)
	}

	account := `{"name":"Ali","email":"ali@example.com","password":"a good password"}`
	registered := post("register", account, http.StatusCreated)
	first := signedIn(registered)
	if strings.Contains(registered.Body.String(), "password") {
		t.Errorf("the response mentions the password: %s", registered.Body)
	}
	cookie := first.cookie
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/api/v1/auth" || cookie.MaxAge != 3600 {
		t.Errorf("unsafe or wrong cookie: %+v", cookie)
	}
	post("register", account, http.StatusConflict)
	post("register", `{"name":"Ali","email":"not-an-email","password":"short"}`, http.StatusBadRequest)
	post("register", `{"name":"   ","email":"b@example.com","password":"a good password"}`, http.StatusBadRequest)
	post("register", `{"name":"B","email":"b@example.com","password":"`+strings.Repeat("م", 40)+`"}`, http.StatusBadRequest)

	me := func(header string, want int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
		request.Header.Set("Authorization", header)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("me: got status %d, want %d: %s", recorder.Code, want, recorder.Body)
		}
		return recorder
	}
	if body := me("Bearer "+first.AccessToken, http.StatusOK).Body.String(); !strings.Contains(body, "ali@example.com") || strings.Contains(body, "password") {
		t.Errorf("unexpected /me: %s", body)
	}
	me("", http.StatusUnauthorized)

	login := `{"email":"ali@example.com","password":"a good password"}`
	post("login", `{"email":"ali@example.com","password":"wrong password"}`, http.StatusUnauthorized)
	phone := signedIn(post("login", `{"email":"ALI@example.com","password":"a good password"}`, http.StatusOK))

	// Rotation: the new token is different, and it works.
	second := signedIn(refresh(first, http.StatusOK))
	if second.cookie.Value == first.cookie.Value {
		t.Fatal("the refresh token did not change")
	}

	// Logout ends that session only, and removes the cookie.
	laptop := signedIn(post("login", login, http.StatusOK))
	if gone := refreshCookie(post("logout", "", http.StatusNoContent, laptop.cookie)); gone.MaxAge >= 0 || gone.Value != "" {
		t.Errorf("logout did not delete the cookie: %+v", gone)
	}
	post("logout", "", http.StatusNoContent) // no cookie is fine too

	// Reusing a spent token ends every session of the user.
	refresh(first, http.StatusUnauthorized)
	refresh(second, http.StatusUnauthorized)
	refresh(phone, http.StatusUnauthorized)

	post("refresh", "", http.StatusUnauthorized)
	post("refresh", "", http.StatusUnauthorized, &http.Cookie{Name: "refresh_token", Value: "made-up"})

	// A blocked account cannot refresh.
	again := signedIn(post("login", login, http.StatusOK))
	if err := db.Exec("UPDATE users SET is_active = false").Error; err != nil {
		t.Fatal(err)
	}
	refresh(again, http.StatusUnauthorized)
	me("Bearer "+again.AccessToken, http.StatusUnauthorized) // the token is valid, the account is not

	// Only hashes are stored.
	var plain int64
	if err := db.Table("refresh_tokens").Where("token_hash = ?", again.cookie.Value).Count(&plain).Error; err != nil {
		t.Fatal(err)
	}
	if plain != 0 {
		t.Error("a refresh token is stored as plain text")
	}
}
