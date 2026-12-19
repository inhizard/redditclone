package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"redditclone/internal/user"
)

var testSecret = []byte("super-secret")

func testUser() *user.User {
	return &user.User{
		ID:       "42",
		Username: "ivan",
	}
}

func claimsWithUser(u *user.User, exp, iat *jwt.NumericDate) *user.Claims {
	return &user.Claims{
		ExpiresAt: exp,
		IssuedAt:  iat,
		User:      u,
	}
}

func sign(t *testing.T, claims jwt.Claims, method jwt.SigningMethod, key []byte) string {
	t.Helper()

	var signingKey any = key
	if method == jwt.SigningMethodNone {
		signingKey = jwt.UnsafeAllowNoneSignatureType
	}

	s, err := jwt.NewWithClaims(method, claims).SignedString(signingKey)
	if err != nil {
		t.Fatalf("не удалось подписать токен: %v", err)
	}
	return s
}

func TestAuth(t *testing.T) {
	u := testUser()
	now := time.Now()

	goodExp := jwt.NewNumericDate(now.Add(time.Hour))
	goodIat := jwt.NewNumericDate(now.Add(-time.Minute))

	validToken := sign(t, claimsWithUser(u, goodExp, goodIat), jwt.SigningMethodHS256, testSecret)

	cases := []struct {
		name       string
		header     string
		wantStatus int
		wantBody   string
		wantNext   bool
	}{
		{
			name:       "нет заголовка Authorization",
			header:     "",
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "missing token"}`,
		},
		{
			name:       "другая схема авторизации",
			header:     "Basic dXNlcjpwYXNz",
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "missing token"}`,
		},
		{
			name:       "схема в нижнем регистре",
			header:     "bearer " + validToken,
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "missing token"}`,
		},
		{
			name:       "пустой токен после Bearer",
			header:     "Bearer ",
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name:       "мусор вместо токена",
			header:     "Bearer abc.def.ghi",
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name:       "лишний пробел после Bearer",
			header:     "Bearer  " + validToken,
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name: "подпись другим секретом",
			header: "Bearer " + sign(t, claimsWithUser(u, goodExp, goodIat),
				jwt.SigningMethodHS256, []byte("another-secret")),
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name: "алгоритм HS512 вместо HS256",
			header: "Bearer " + sign(t, claimsWithUser(u, goodExp, goodIat),
				jwt.SigningMethodHS512, testSecret),
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name: "алгоритм none (токен без подписи)",
			header: "Bearer " + sign(t, claimsWithUser(u, goodExp, goodIat),
				jwt.SigningMethodNone, nil),
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name: "просроченный токен",
			header: "Bearer " + sign(t, claimsWithUser(u,
				jwt.NewNumericDate(now.Add(-time.Hour)),
				jwt.NewNumericDate(now.Add(-2*time.Hour))),
				jwt.SigningMethodHS256, testSecret),
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name: "нет claim exp",
			header: "Bearer " + sign(t, claimsWithUser(u, nil, goodIat),
				jwt.SigningMethodHS256, testSecret),
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name: "iat в будущем",
			header: "Bearer " + sign(t, claimsWithUser(u,
				jwt.NewNumericDate(now.Add(2*time.Hour)),
				jwt.NewNumericDate(now.Add(time.Hour))),
				jwt.SigningMethodHS256, testSecret),
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"message": "invalid token"}`,
		},
		{
			name:       "валидный токен",
			header:     "Bearer " + validToken,
			wantStatus: http.StatusOK,
			wantBody:   "ok",
			wantNext:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				nextCalled bool
				gotUser    *user.User
				gotOK      bool
			)

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				gotUser, gotOK = GetUser(r.Context())
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("ok"))
			})

			req := httptest.NewRequest(http.MethodGet, "/api/private", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()

			Auth(testSecret)(next).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("статус: получили %d, хотим %d", rec.Code, tc.wantStatus)
			}

			if body := strings.TrimSpace(rec.Body.String()); body != tc.wantBody {
				t.Errorf("тело: получили %q, хотим %q", body, tc.wantBody)
			}

			if nextCalled != tc.wantNext {
				t.Errorf("вызов next: получили %v, хотим %v", nextCalled, tc.wantNext)
			}

			if tc.wantNext {
				if !gotOK {
					t.Fatal("GetUser не нашёл пользователя в контексте")
				}
				if !reflect.DeepEqual(gotUser, u) {
					t.Errorf("пользователь: получили %+v, хотим %+v", gotUser, u)
				}
			}
		})
	}
}
func TestAuthTokenWithoutUser(t *testing.T) {
	now := time.Now()
	token := sign(t, claimsWithUser(nil,
		jwt.NewNumericDate(now.Add(time.Hour)),
		jwt.NewNumericDate(now)),
		jwt.SigningMethodHS256, testSecret)

	var gotUser *user.User
	var gotOK bool

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUser, gotOK = GetUser(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	Auth(testSecret)(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ожидали 200 (текущее поведение), получили %d", rec.Code)
	}
	if gotUser != nil || !gotOK {
		t.Errorf("ожидали (nil, true), получили (%v, %v)", gotUser, gotOK)
	}
}

func TestGetUser(t *testing.T) {
	t.Run("пустой контекст", func(t *testing.T) {
		u, ok := GetUser(context.Background())
		if u != nil || ok {
			t.Errorf("ожидали (nil, false), получили (%v, %v)", u, ok)
		}
	})

	t.Run("значение другого типа под тем же ключом", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), userContextKey, "просто строка")
		u, ok := GetUser(ctx)
		if u != nil || ok {
			t.Errorf("ожидали (nil, false), получили (%v, %v)", u, ok)
		}
	})

	t.Run("корректный пользователь", func(t *testing.T) {
		want := testUser()
		ctx := context.WithValue(context.Background(), userContextKey, want)
		got, ok := GetUser(ctx)
		if !ok {
			t.Fatal("ожидали ok = true")
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("получили %+v, хотим %+v", got, want)
		}
	})

	t.Run("nil-указатель в контексте", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), userContextKey, (*user.User)(nil))
		u, ok := GetUser(ctx)
		if u != nil || !ok {
			t.Errorf("ожидали (nil, true), получили (%v, %v)", u, ok)
		}
	})
}
