package JWT

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kataras/iris/v12"
)

func JwtGetKeyResful(app *iris.Application) {
	app.Get("/generate-keys", GetJwtKey)
}

func GetJwtKey(ctx iris.Context) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		ctx.StatusCode(500)
		ctx.WriteString("Failed to generate private key: " + err.Error())
		return
	}

	// 公鑰
	pubKey := &privKey.PublicKey

	// 私鑰轉 Base64
	privBytes := x509.MarshalPKCS1PrivateKey(privKey)
	privBase64 := base64.StdEncoding.EncodeToString(privBytes)

	// 公鑰轉 Base64
	pubBytes, err := x509.MarshalPKIXPublicKey(pubKey)
	if err != nil {
		ctx.StatusCode(500)
		ctx.WriteString("Failed to marshal public key: " + err.Error())
		return
	}
	pubBase64 := base64.StdEncoding.EncodeToString(pubBytes)

	ctx.JSON(iris.Map{
		"private_key": privBase64,
		"public_key":  pubBase64,
	})
}

// 讀 Base64 公私鑰
func LoadPrivateKeyFromBase64(privBase64 string) (*rsa.PrivateKey, error) {
	privBytes, err := base64.StdEncoding.DecodeString(privBase64)
	if err != nil {
		return nil, fmt.Errorf("decode private key failed: %v", err)
	}
	return x509.ParsePKCS1PrivateKey(privBytes)
}

func LoadPublicKeyFromBase64(pubBase64 string) (*rsa.PublicKey, error) {
	if pubBase64 == "" {
		return nil, fmt.Errorf("public key string is empty")
	}

	// Base64 decode
	pubBytes, err := base64.StdEncoding.DecodeString(pubBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode Base64 public key: %v", err)
	}

	// 解析成公鑰 interface
	pubInterface, err := x509.ParsePKIXPublicKey(pubBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PKIX public key: %v", err)
	}

	// 斷言為 RSA 公鑰
	pubKey, ok := pubInterface.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("decoded public key is not RSA")
	}

	return pubKey, nil
}

// 生成 JWT
func GenerateJWT(privateKey *rsa.PrivateKey, claims jwt.MapClaims) (string, error) {
	if _, ok := claims["exp"]; !ok {
		claims["exp"] = time.Now().Add(time.Hour).Unix()
	}
	if _, ok := claims["iat"]; !ok {
		claims["iat"] = time.Now().Unix()
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(privateKey)
}

// 驗證 JWT
func ParseJWT(tokenString string, publicKey *rsa.PublicKey) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})
}

// 解析 Header/Payload
func DecodeJWTHeaderPayload(tokenString string) (header, payload map[string]interface{}, err error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, nil, fmt.Errorf("invalid JWT format")
	}

	// Header
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, nil, fmt.Errorf("decode header failed: %v", err)
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, nil, fmt.Errorf("unmarshal header failed: %v", err)
	}

	// Payload
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, nil, fmt.Errorf("decode payload failed: %v", err)
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil, nil, fmt.Errorf("unmarshal payload failed: %v", err)
	}

	return header, payload, nil
}
