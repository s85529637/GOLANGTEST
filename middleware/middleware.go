package middleware

import (
	"bytes"
	"fmt"
	"io"

	"github.com/kataras/iris/v12"
)

// 日誌中介層
func LogMiddleware(ctx iris.Context) {
	// 輸出請求的資訊
	body, err := ctx.GetBody()
	if err != nil {
		fmt.Println("讀取 Body 失敗:", err)
	} else {
		fmt.Println("Request Body:", string(body))

		ctx.Request().Body = io.NopCloser(bytes.NewBuffer(body))
	}
	fmt.Println("Request received:", ctx.Method(), ctx.Path())
	ctx.Next() // 繼續執行下一個中介層或路由處理
}
