package main

import (
	"gotest/JWT"
	"gotest/middleware"

	"gotest/config"

	"github.com/kataras/iris/v12"
)

func main() {

	config.LoadConfig()

	app := iris.New()

	app.Get("/selftest", JWT.SelfTestHandler(config.CurrentPartner.Private, config.CurrentPartner.Public))

	// 註冊中介軟體
	app.Use(middleware.LogAndJWTMiddleware())
	app.Post("/some-protected-api", func(ctx iris.Context) {
		payload := ctx.Values().Get("jwtClaims").(map[string]interface{})
		gamePlatform := payload["GamePlatformName"].(string)
		userID := payload["UserID"].(string)

		ctx.JSON(iris.Map{
			"gamePlatform": gamePlatform,
			"userID":       userID,
		})
	})
	//註冊學生路由
	//RESTful.RegisterStudentRoutes(app)
	//JWT.JwtGetKeyResful(app)
	// 啟動應用，監聽端口 8080
	app.Run(iris.Addr(":8080"))
}
