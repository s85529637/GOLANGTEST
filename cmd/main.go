package main

import (
	"fmt"
	"log"
	"os"

	"gotest/forward"

	// 匿名匯入，觸發各平台套件的 init() 自動註冊
	_ "gotest/platforms/nextspin"
	_ "gotest/platforms/other"
)

func main() {
	// 設定預設服務（找不到平台時使用）
	forward.SetDefault(FallbackService{})

	platform := os.Getenv("PLATFORM") // 例如設 NEXTSPIN 看結果
	url := "game-url"

	svc, ok := forward.Resolve(platform)
	if !ok {
		log.Printf("platform %q 未註冊，使用 Default(%s)\n", platform, svc.Name())
	}

	fmt.Println(svc.Forward(url))
}

// 預設服務
type FallbackService struct{}

func (FallbackService) Forward(url string) string { return "DEFAULT: " + url }
func (FallbackService) Name() string              { return "DEFAULT" }
