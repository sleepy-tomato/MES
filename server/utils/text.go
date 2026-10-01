package utils

import "strings"

// EscapeLike 转义 LIKE 通配符（Postgres 默认转义符为反斜杠），
// 避免用户输入 %/_ 扰动匹配语义
func EscapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
