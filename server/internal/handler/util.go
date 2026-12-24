// 通用小工具
package handler

import "strconv"

// atoiOr 解析整数，失败时用默认值
func atoiOr(v string, def int) int {
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	return def
}
