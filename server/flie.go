package server

import (
	"path/filepath"
	"strings"
)

type fileServer struct {
	IgnoreFolders []string // 要忽略的文件夹列表（相对路径中的文件夹名）
}

func NewfileServer() *fileServer {
	return &fileServer{}
}

func (d *fileServer) LoadIgnoreFolders() {
	d.IgnoreFolders = []string{
		"nebulai_II.open_compute_err_logs",
		"open_compute_user_finish_farm_tasks*",
		// 可以在这里添加更多要忽略的文件夹
	}
}

// 检查路径是否应该被忽略（支持通配符匹配）
func (d *fileServer) ShouldIgnorePath(relativePath string) bool {
	// 将路径按 "/" 分割
	parts := strings.Split(relativePath, "/")

	for _, folder := range d.IgnoreFolders {
		// 检查是否包含通配符
		if strings.Contains(folder, "*") || strings.Contains(folder, "?") {
			// 使用通配符匹配
			for _, part := range parts {
				matched, err := filepath.Match(folder, part)
				if err == nil && matched {
					return true
				}
			}
		} else {
			// 精确匹配（保持原有逻辑）
			if strings.Contains(relativePath, "/"+folder+"/") ||
				strings.Contains(relativePath, folder+"/") {
				return true
			}
		}
	}
	return false
}
