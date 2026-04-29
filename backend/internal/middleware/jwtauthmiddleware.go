package middleware

import (
	"community-forum/internal/model"
	"community-forum/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
)

type JwtAuthMiddleware struct {
	secret string
}

func NewJwtAuthMiddleware(secret string) *JwtAuthMiddleware {
	return &JwtAuthMiddleware{
		secret: secret,
	}
}

func (m *JwtAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			m.writeError(w, http.StatusUnauthorized, "未授权访问")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			m.writeError(w, http.StatusUnauthorized, "无效的认证格式")
			return
		}

		claims, err := utils.ParseToken(parts[1], m.secret)
		if err != nil {
			logx.Errorf("JWT验证失败: %v", err)
			m.writeError(w, http.StatusUnauthorized, "无效的令牌")
			return
		}

		r.Header.Set("X-User-ID", strconv.FormatInt(claims.UserID, 10))
		r.Header.Set("X-Username", claims.Username)
		r.Header.Set("X-Role", claims.Role)

		next(w, r)
	}
}

func (m *JwtAuthMiddleware) writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	
	resp := model.ErrorResponse(code, message)
	json.NewEncoder(w).Encode(resp)
}
