package main

import (
	"gotest/config"
	"log"

	"github.com/golang-jwt/jwt/v5"
)

func main() {

	config.LoadConfig("config.yaml")

	partner, err := config.GetPartnerKey("JDB")
	if err != nil {
		log.Fatal(err)
	}

	privKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(partner.Private))
	if err != nil {
		log.Fatal(err)
	}
	//data, err := os.ReadFile("config.json")
	//if err != nil {
	//	log.Fatal("Error reading config file:", err)
	//}
	//
	//var config models.Config
	//
	//err = json.Unmarshal(data, &config)
	//if err != nil {
	//	log.Fatal("Error parsing JSON:", err)
	//}
	//
	//app := iris.New()
	//
	//// 註冊中介軟體
	//app.Use(middleware.LogMiddleware)
	//
	//// 註冊學生路由
	//RESTful.RegisterStudentRoutes(app)
	//
	//// 啟動應用，監聽端口 8080
	//app.Run(iris.Addr(":8080"))
}
