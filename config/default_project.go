package config

import (
	"os"
	"strings"
	"sync"
)

// XRequestProjectDefault 是内置默认值。获取运行时项目请使用 DefaultProjectID。
const XRequestProjectDefault = "default"

var defaultProject = struct {
	sync.RWMutex
	configured string
	override   string
}{configured: strings.TrimSpace(os.Getenv("DEFAULT_PROJECT_ID"))}

// ApplyDefaultProjectID 加载应用配置，不覆盖调用方手动指定的项目。
func ApplyDefaultProjectID(id string) {
	if id = strings.TrimSpace(id); id != "" {
		defaultProject.Lock()
		defaultProject.configured = id
		defaultProject.Unlock()
	}
}

// SetDefaultProjectID 设置进程级默认项目，忽略空值。
func SetDefaultProjectID(id string) {
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	defaultProject.Lock()
	defaultProject.override = id
	defaultProject.Unlock()
}

// ResetDefaultProjectID 清除手动设置，恢复使用应用配置或启动时的环境变量。
func ResetDefaultProjectID() {
	defaultProject.Lock()
	defaultProject.override = ""
	defaultProject.Unlock()
}

// DefaultProjectID 返回当前默认项目。
func DefaultProjectID() string {
	defaultProject.RLock()
	defer defaultProject.RUnlock()
	if defaultProject.override != "" {
		return defaultProject.override
	}
	if defaultProject.configured != "" {
		return defaultProject.configured
	}
	return XRequestProjectDefault
}

// ResolveProjectID 仅在调用方未指定项目时使用默认值。
func ResolveProjectID(id string) string {
	if id == "" {
		return DefaultProjectID()
	}
	return id
}
