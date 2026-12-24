// 浏览器网络记录：上报落库、查库查询（后台分页/详情/筛选）、删除接口与采集侧查询辅助
// 记录由页面 hook 生成后异步上报，所有查询统一查 SQLite，不再经扩展实时读取
package handler

import (
	"encoding/json"
	"strconv"
	"strings"

	"webwright/server/internal/store"
)

// ---------- 投影解析：规则与旧扩展 networkReader 保持一致 ----------

// networkPathSegment 路径的一段：a.b、arr[]、arr[0]
type networkPathSegment struct {
	key      string
	mapAll   bool
	index    int
	hasIndex bool
}

// parseNetworkPath 解析路径表达式；`.` 过滤空段，空表达式返回空切片
func parseNetworkPath(expr string) []networkPathSegment {
	segments := make([]networkPathSegment, 0)
	for _, raw := range strings.Split(strings.TrimSpace(expr), ".") {
		if raw == "" {
			continue
		}
		open := strings.Index(raw, "[")
		if open < 0 || !strings.HasSuffix(raw, "]") {
			segments = append(segments, networkPathSegment{key: raw})
			continue
		}
		key := raw[:open]
		inside := raw[open+1 : len(raw)-1]
		if inside == "" {
			segments = append(segments, networkPathSegment{key: key, mapAll: true})
			continue
		}
		index, err := strconv.Atoi(inside)
		if err != nil {
			segments = append(segments, networkPathSegment{key: key})
			continue
		}
		segments = append(segments, networkPathSegment{key: key, index: index, hasIndex: true})
	}
	return segments
}

// resolveNetworkPath 沿路径取值，返回命中的非空值列表；沿途缺失的节点直接跳过
func resolveNetworkPath(root any, segments []networkPathSegment) []any {
	current := []any{root}
	for _, segment := range segments {
		next := make([]any, 0)
		for _, node := range current {
			obj, ok := node.(map[string]any)
			if !ok || obj == nil {
				continue
			}
			value, exists := obj[segment.key]
			if !exists {
				continue
			}
			if segment.mapAll {
				if list, ok := value.([]any); ok {
					next = append(next, list...)
				}
				continue
			}
			if segment.hasIndex {
				if list, ok := value.([]any); ok && segment.index < len(list) {
					next = append(next, list[segment.index])
				}
				continue
			}
			next = append(next, value)
		}
		current = next
	}
	out := make([]any, 0, len(current))
	for _, value := range current {
		if value != nil {
			out = append(out, value)
		}
	}
	return out
}

// pickNetworkValue 按字段路径取值：带 [] 返回数组，否则返回第一个值，缺失返回 nil
func pickNetworkValue(root any, expression string) any {
	segments := parseNetworkPath(expression)
	values := resolveNetworkPath(root, segments)
	for _, segment := range segments {
		if segment.mapAll {
			return values
		}
	}
	if len(values) == 0 {
		return nil
	}
	return values[0]
}

// pickNetworkRecords 在响应体里按 path 展开元素并用 pick 裁字段，返回条目、跳过数与页面地址
func pickNetworkRecords(records []store.NetworkRecord, path string, pick map[string]string, maxItems int) ([]map[string]any, int, string) {
	rootSegments := parseNetworkPath(path)
	items := make([]map[string]any, 0)
	skipped := 0
	pageURL := ""

	for _, record := range records {
		if pageURL == "" {
			pageURL = record.PageURL
		}
		var body any
		if err := json.Unmarshal([]byte(record.ResBody), &body); err != nil {
			skipped += 1
			continue
		}
		resolved := []any{body}
		if len(rootSegments) > 0 {
			resolved = resolveNetworkPath(body, rootSegments)
		}
		// path 指向数组时按元素逐个展开
		nodes := make([]any, 0, len(resolved))
		for _, node := range resolved {
			if list, ok := node.([]any); ok {
				nodes = append(nodes, list...)
			} else {
				nodes = append(nodes, node)
			}
		}
		for _, node := range nodes {
			if node == nil {
				continue
			}
			picked := make(map[string]any, len(pick))
			for key, expression := range pick {
				picked[key] = pickNetworkValue(node, expression)
			}
			items = append(items, picked)
			if len(items) >= maxItems {
				return items, skipped, pageURL
			}
		}
	}
	return items, skipped, pageURL
}

// atoi64Or 解析查询参数里的 64 位整数，失败用默认值
func atoi64Or(text string, fallback int64) int64 {
	text = strings.TrimSpace(text)
	if text == "" {
		return fallback
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return fallback
	}
	return value
}
