package forward

import (
	"fmt"
	"strings"
	"sync"
)

// 介面：各平台需實作
type Service interface {
	Forward(url string) string
	Name() string
}

var (
	mu        sync.RWMutex
	registry  = map[string]Service{}
	defaultSV Service
)

// 註冊：通常在平台套件的 init() 呼叫
func Register(name string, svc Service) {
	if svc == nil {
		panic("forward: Register called with nil service")
	}
	key := norm(name)

	mu.Lock()
	defer mu.Unlock()

	if _, exists := registry[key]; exists {
		panic(fmt.Sprintf("forward: duplicate register for %q", key))
	}
	registry[key] = svc
}

// 設定預設服務（找不到對應平台時回退）
func SetDefault(svc Service) {
	if svc == nil {
		panic("forward: default service cannot be nil")
	}
	mu.Lock()
	defer mu.Unlock()
	defaultSV = svc
}

// 解析平台字串取得服務（回傳 svc, exactMatch）
func Resolve(name string) (Service, bool) {
	key := norm(name)

	mu.RLock()
	defer mu.RUnlock()

	if svc, ok := registry[key]; ok {
		return svc, true
	}
	if defaultSV != nil {
		return defaultSV, false
	}
	return nil, false
}

// 列出所有註冊的平台 key（除錯用）
func List() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	return out
}

func norm(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
