package middleware

import (
	"community-forum/internal/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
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
			httpx.Error(w, httpx.NewErrCodeMsg(http.StatusUnauthorized, "未授权访问"))
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			httpx.Error(w, httpx.NewErrCodeMsg(http.StatusUnauthorized, "无效的认证格式"))
			return
		}

		claims, err := utils.ParseToken(parts[1], m.secret)
		if err != nil {
			logx.Errorf("JWT验证失败: %v", err)
			httpx.Error(w, httpx.NewErrCodeMsg(http.StatusUnauthorized, "无效的令牌"))
			return
		}

		r.Header.Set("X-User-ID", strconv.FormatInt(claims.UserID, 10))
		r.Header.Set("X-Username", claims.Username)
		r.Header.Set("X-Role", claims.Role)

		next(w, r)
	}
}
