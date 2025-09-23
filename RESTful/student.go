package RESTful

import (
	"gotest/models"

	"github.com/kataras/iris/v12"

	"fmt"
)

// 註冊學生路由
func RegisterStudentRoutes(app *iris.Application) {
	app.Get("/student/{name:string}", getStudent)
	app.Post("/student", createStudent)
}

// 處理 GET 請求，根據名字返回學生資料
func getStudent(ctx iris.Context) {
	var config models.Config
	fmt.Println("App Name:", config.AppName)
	fmt.Println("Port:", config.Port)
	fmt.Println("Debug Mode:", config.DebugMode)
	fmt.Println("Database Host:", config.Database.Host)
	name := ctx.Params().Get("name")
	ctx.JSON(iris.Map{"Student Name": name})
}

// 處理 POST 請求，創建學生並返回資料
func createStudent(ctx iris.Context) {
	var student models.Student

	if err := ctx.ReadJSON(&student); err != nil {
		ctx.StatusCode(iris.StatusBadRequest)
		ctx.JSON(iris.Map{"message": "Invalid input"})
		return
	}
	ctx.JSON(iris.Map{
		"message": "Student created",
		"student": student,
	})
}
