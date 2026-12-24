// 原在 handler/job.go（BOSS 岗位接口）里，剪枝后剩这两个通用小工具
package handler

import "strconv"

// atoiOr 解析整数，失败时用默认值
func atoiOr(v string, def int) int {
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	return def
}
