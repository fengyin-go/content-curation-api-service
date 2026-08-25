// Package utils 提供通用工具函数。
package utils

import (
	"strings"
	"unicode"
)

// ContainsString 检查切片中是否包含指定字符串。
func ContainsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

// RemoveString 从切片中移除第一个匹配的字符串。
func RemoveString(slice []string, target string) ([]string, bool) {
	for i, s := range slice {
		if s == target {
			return append(slice[:i], slice[i+1:]...), true
		}
	}
	return slice, false
}

// TrimSpaceAll 对字符串切片中每个元素执行 TrimSpace。
func TrimSpaceAll(slice []string) []string {
	out := make([]string, 0, len(slice))
	for _, s := range slice {
		if v := strings.TrimSpace(s); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// IsBlank 判断字符串是否仅包含空白字符。
func IsBlank(s string) bool {
	for _, r := range s {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// DefaultString 如果 s 为空则返回 def，否则返回 s。
func DefaultString(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}
