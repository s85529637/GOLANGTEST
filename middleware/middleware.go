package middleware

import (
	"net/http"
	"strings"

	"gotest/JWT"
	"gotest/config"

	"github.com/kataras/iris/v12"
)

// 日誌中介層
func LogAndJWTMiddleware() iris.Handler {
	// 先從設定檔讀公鑰
	pubKey, err := JWT.LoadPublicKeyFromBase64(config.CurrentPartner.Public)
	if err != nil {
		panic("無法讀取公鑰: " + err.Error())
	}

	return func(ctx iris.Context) {
		// 1. 讀 Authorization Header
		auth := ctx.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			ctx.StatusCode(http.StatusUnauthorized)
			ctx.JSON(iris.Map{"error": "Missing or invalid Authorization header"})
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		// 2. 驗證 JWT 簽章
		token, err := JWT.ParseJWT(tokenStr, pubKey)
		if err != nil || !token.Valid {
			ctx.StatusCode(http.StatusUnauthorized)
			ctx.JSON(iris.Map{"error": "Invalid or expired JWT"})
			return
		}

		// 3. 解析 Payload 並放入 Context
		_, payload, err := JWT.DecodeJWTHeaderPayload(tokenStr)
		if err != nil {
			ctx.StatusCode(http.StatusUnauthorized)
			ctx.JSON(iris.Map{"error": "Invalid JWT payload"})
			return
		}

		ctx.Values().Set("jwtClaims", payload)

		// 4. 繼續執行下一個 handler
		ctx.Next()
	}
}
