package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const (
	CtxTenant ctxKey = "tenant"
	CtxUser   ctxKey = "user"
	CtxRole   ctxKey = "role"
)

type Claims struct {
	Tenant string `json:"tenant"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

var jwtSecret []byte

func SetJWTSecret(s string) { jwtSecret = []byte(s) }

func Secret() []byte { return jwtSecret }

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// JWT valida Authorization: Bearer <token> e inyecta tenant/user/role.
func JWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			writeErr(w, 401, "falta header Authorization Bearer")
			return
		}
		raw := strings.TrimPrefix(h, "Bearer ")
		tok, err := jwt.ParseWithClaims(raw, &Claims{}, func(t *jwt.Token) (any, error) {
			return jwtSecret, nil
		})
		if err != nil || !tok.Valid {
			writeErr(w, 401, "token inválido")
			return
		}
		c := tok.Claims.(*Claims)
		ctx := context.WithValue(r.Context(), CtxTenant, c.Tenant)
		ctx = context.WithValue(ctx, CtxUser, c.Subject)
		ctx = context.WithValue(ctx, CtxRole, c.Role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Tenant valida que el header X-Tenant-ID coincida con el del token.
func Tenant(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("X-Tenant-ID")
		t, _ := r.Context().Value(CtxTenant).(string)
		if h != "" && t != "" && h != t {
			writeErr(w, 403, "X-Tenant-ID no coincide con el del token")
			return
		}
		if t == "" && h != "" {
			ctx := context.WithValue(r.Context(), CtxTenant, h)
			r = r.WithContext(ctx)
		}
		if TenantFrom(r.Context()) == "" {
			writeErr(w, 400, "tenant no resuelto")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireRole exige uno de los roles dados.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, _ := r.Context().Value(CtxRole).(string)
			if !allowed[role] {
				writeErr(w, 403, "rol no autorizado")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func TenantFrom(ctx context.Context) string {
	v, _ := ctx.Value(CtxTenant).(string)
	return v
}

func UserFrom(ctx context.Context) string {
	v, _ := ctx.Value(CtxUser).(string)
	return v
}
