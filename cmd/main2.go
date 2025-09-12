package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
)

type DatabaseConfig struct {
	Host     string `json:"Host"`
	Port     int    `json:"Port"`
	User     string `json:"User"`
	Password string `json:"Password"`
	DBName   string `json:"DBName"`
}

type Config struct {
	AppName   string         `json:"AppName"`
	Port      int            `json:"Port"`
	DebugMode bool           `json:"DebugMode"`
	Database  DatabaseConfig `json:"Database"`
}

func main() {
	data, err := ioutil.ReadFile("config.json")
	if err != nil {
		log.Fatal("Error reading config file:", err)
	}

	var config Config

	err = json.Unmarshal(data, &config)
	if err != nil {
		log.Fatal("Error parsing JSON:", err)
	}

	fmt.Println("App Name:", config.AppName)
	fmt.Println("Port:", config.Port)
	fmt.Println("Debug Mode:", config.DebugMode)
	fmt.Println("Database Host:", config.Database.Host)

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
