package middleware

import (
	"net/http"
)

// RequireRole 检查用户角色
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetUserFromContext(r)
			if claims == nil {
				http.Error(w, `{"error":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}

			for _, role := range allowedRoles {
				if claims.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			http.Error(w, `{"error":"Forbidden: insufficient permissions"}`, http.StatusForbidden)
		})
	}
}

// IsHRBPOrAdmin 检查是否是 HRBP 或管理员
func IsHRBPOrAdmin(role string) bool {
	return role == "hrbp" || role == "admin"
}

// IsAdmin 检查是否是管理员
func IsAdmin(role string) bool {
	return role == "admin"
}
