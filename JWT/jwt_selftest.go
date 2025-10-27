package JWT

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kataras/iris/v12"
)

// SelfTestHandler 回傳 iris.Handler，可直接註冊路由
func SelfTestHandler(privKeyBase64, pubKeyBase64 string) iris.Handler {
	return func(ctx iris.Context) {
		// 1. 解析私鑰 / 公鑰
		privKey, err := LoadPrivateKeyFromBase64(privKeyBase64)
		if err != nil {
			ctx.StatusCode(http.StatusInternalServerError)
			ctx.JSON(iris.Map{"error": "Load private key failed: " + err.Error()})
			return
		}

		pubKey, err := LoadPublicKeyFromBase64(pubKeyBase64)
		if err != nil {
			ctx.StatusCode(http.StatusInternalServerError)
			ctx.JSON(iris.Map{"error": "Load public key failed: " + err.Error()})
			return
		}

		// 2. 準備 Payload
		claims := jwt.MapClaims{
			"GamePlatformName": "Poker",
			"UserID":           "User123",
			"exp":              time.Now().Add(time.Hour).Unix(),
			"iat":              time.Now().Unix(),
			"lang":             "zh-TW",
		}

		// 3. 產生 JWT
		tokenStr, err := GenerateJWT(privKey, claims)
		if err != nil {
			ctx.StatusCode(http.StatusInternalServerError)
			ctx.JSON(iris.Map{"error": "Generate JWT failed: " + err.Error()})
			return
		}

		// 4. 驗證 JWT
		token, err := ParseJWT(tokenStr, pubKey)
		if err != nil || !token.Valid {
			ctx.StatusCode(http.StatusUnauthorized)
			ctx.JSON(iris.Map{"error": "JWT verification failed: " + err.Error()})
			return
		}

		// 5. 解析 Payload
		_, payload, err := DecodeJWTHeaderPayload(tokenStr)
		if err != nil {
			ctx.StatusCode(http.StatusInternalServerError)
			ctx.JSON(iris.Map{"error": "Decode payload failed: " + err.Error()})
			return
		}

		// 6. 回傳結果
		ctx.JSON(iris.Map{
			"jwt":     tokenStr,
			"payload": payload,
			"status":  "Self-test successful",
		})
	}
}
