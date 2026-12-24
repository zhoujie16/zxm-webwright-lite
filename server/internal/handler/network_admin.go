// 浏览器网络记录管理接口：扩展上报、后台分页筛选/详情查询、清空与单条删除
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"webwright/server/internal/agent"
	"webwright/server/internal/httpx"
	"webwright/server/internal/store"
	"webwright/server/internal/vlogs"
)

// networkUploadRequest 扩展上报的单条记录
type networkUploadRequest struct {
	UUID       string            `json:"uuid"`
	Client     string            `json:"client"`
	TabID      int               `json:"tabId"`
	PageID     string            `json:"pageId"`
	Seq        int               `json:"seq"`
	Kind       string            `json:"kind"`
	Method     string            `json:"method"`
	URL        string            `json:"url"`
	PageURL    string            `json:"pageUrl"`
	StartAt    int64             `json:"startAt"`
	DurationMs int64             `json:"durationMs"`
	Status     int               `json:"status"`
	StatusText string            `json:"statusText"`
	ReqHeaders map[string]string `json:"reqHeaders"`
	ReqBody    string            `json:"reqBody"`
	ResHeaders map[string]string `json:"resHeaders"`
	ResBody    string            `json:"resBody"`
	Error      string            `json:"error"`
}

// networkUploadMaxBody 单条上报请求体上限：响应体原样入库，较大接口的报文加 JSON 转义后可能超过全局 20MB 上限
const networkUploadMaxBody = 64 << 20

// BrowserNetworkUpload 网络记录资源接口：POST 接收扩展上报的单条记录并落库，
// DELETE 删除全部记录（后台清空用）；同 uuid 重复上报按幂等处理，仍返回成功，避免扩展重试时当失败
func BrowserNetworkUpload(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		if r.Method == http.MethodDelete {
			removed, err := st.DeleteAllNetworkRecords()
			if err != nil {
				vlogs.Errorf("删除全部网络记录失败: %v", err)
				httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "delete failed"})
				return
			}
			httpx.WriteJSON(w, http.StatusOK, map[string]any{
				"ok": true, "data": map[string]any{"removed": removed}, "error": "",
			})
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req networkUploadRequest
		r.Body = http.MaxBytesReader(w, r.Body, networkUploadMaxBody)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(req.UUID) == "" {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "uuid required"})
			return
		}

		rec := store.NetworkRecord{
			UUID:       req.UUID,
			Client:     req.Client,
			TabID:      req.TabID,
			PageID:     req.PageID,
			Seq:        req.Seq,
			Kind:       req.Kind,
			Method:     req.Method,
			URL:        req.URL,
			PageURL:    req.PageURL,
			StartAt:    req.StartAt,
			ReceivedAt: time.Now().UnixMilli(),
			DurationMs: req.DurationMs,
			Status:     req.Status,
			StatusText: req.StatusText,
			ReqHeaders: req.ReqHeaders,
			ReqBody:    req.ReqBody,
			ResHeaders: req.ResHeaders,
			ResBody:    req.ResBody,
			Error:      req.Error,
		}
		if err := st.InsertNetworkRecord(rec); err != nil {
			vlogs.Errorf("写入网络记录失败 %s: %v", req.UUID, err)
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "insert failed"})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

// BrowserNetworkRecordDelete 删除单条网络记录（后台表格删除用）
func BrowserNetworkRecordDelete(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		id := atoi64Or(r.PathValue("id"), 0)
		if id <= 0 {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid id"})
			return
		}
		removed, err := st.DeleteNetworkRecord(id)
		if err != nil {
			vlogs.Errorf("删除网络记录失败 id=%d: %v", id, err)
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "delete failed"})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"ok": true, "data": map[string]any{"removed": removed}, "error": "",
		})
	}
}

// networkRequest 查库接口参数：filter 按 URL 子串过滤；
// since 按前端记录时间（13 位毫秒）只查之后产生的记录；pageId 限定页面实例；
// client/method/status/from/to 为后台筛选条件；page/pageSize 开启后台分页列表模式（tabId=0 不限标签页）；
// uuid 查单条详情（返回完整请求/响应体）；withBody=false 时列表不返回大字段；
// 传了 pick 走后端投影模式，由后端在上报的响应体里切字段
type networkRequest struct {
	TabID       int               `json:"tabId"`
	Client      string            `json:"client"`
	Method      string            `json:"method"`
	Status      *int              `json:"status"`
	From        int64             `json:"from"`
	To          int64             `json:"to"`
	Filter      string            `json:"filter"`
	Limit       int               `json:"limit"`
	Since       int64             `json:"since"`
	PageID      string            `json:"pageId"`
	Page        int               `json:"page"`
	PageSize    int               `json:"pageSize"`
	UUID        string            `json:"uuid"`
	WithBody    *bool             `json:"withBody"`
	Path        string            `json:"path"`
	Pick        map[string]string `json:"pick"`
	BodyOnly    bool              `json:"bodyOnly"`
	RecordStart int               `json:"recordStart"`
	RecordCount int               `json:"recordCount"`
}

// BrowserNetwork 查询页面已上报的网络请求记录（查库，只含 XHR 与 fetch）
func BrowserNetwork(st *store.Store, hub *agent.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.AllowCORS(w)
		if httpx.HandleOptions(w, r) {
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req networkRequest
		if r.Method == http.MethodPost {
			// 允许空请求体，解析失败时全部退回查询参数
			if err := httpx.DecodeJSON(w, r, &req); err != nil {
				req = networkRequest{}
			}
		}
		q := r.URL.Query()
		if req.TabID == 0 {
			req.TabID = atoiOr(q.Get("tabId"), 0)
		}
		if req.Filter == "" {
			req.Filter = q.Get("filter")
		}
		if req.Limit == 0 {
			req.Limit = atoiOr(q.Get("limit"), 0)
		}
		if req.Since == 0 {
			req.Since = atoi64Or(q.Get("since"), 0)
		}
		if req.PageID == "" {
			req.PageID = q.Get("pageId")
		}
		if req.Path == "" {
			req.Path = q.Get("path")
		}
		if req.RecordStart == 0 {
			req.RecordStart = atoiOr(q.Get("recordStart"), 0)
		}
		if req.RecordCount == 0 {
			req.RecordCount = atoiOr(q.Get("recordCount"), 0)
		}
		if !req.BodyOnly {
			req.BodyOnly = q.Get("bodyOnly") == "1"
		}
		if req.RecordStart < 0 {
			req.RecordStart = 0
		}
		if req.RecordCount < 0 {
			req.RecordCount = 0
		}

		if req.Client == "" {
			req.Client = q.Get("client")
		}
		if req.Method == "" {
			req.Method = q.Get("method")
		}
		if req.Status == nil {
			if raw := strings.TrimSpace(q.Get("status")); raw != "" {
				if value, err := strconv.Atoi(raw); err == nil {
					req.Status = &value
				}
			}
		}
		if req.From == 0 {
			req.From = atoi64Or(q.Get("from"), 0)
		}
		if req.To == 0 {
			req.To = atoi64Or(q.Get("to"), 0)
		}
		if req.Page == 0 {
			req.Page = atoiOr(q.Get("page"), 0)
		}
		if req.PageSize == 0 {
			req.PageSize = atoiOr(q.Get("pageSize"), 0)
		}
		if req.UUID == "" {
			req.UUID = q.Get("uuid")
		}
		if req.WithBody == nil {
			if raw := strings.TrimSpace(q.Get("withBody")); raw != "" {
				value := raw != "0" && raw != "false"
				req.WithBody = &value
			}
		}

		// tabId 省略时沿用旧语义：取当前活动标签页；
		// 后台分页列表（page>0）、按 uuid 查详情、pick 投影模式都不依赖活动标签页，tabId=0 表示不限
		if req.TabID == 0 && hub != nil && req.Page == 0 && req.UUID == "" && len(req.Pick) == 0 {
			tabID, err := activeTabID(r.Context(), hub)
			if err != nil {
				writeDispatchError(w, "network", err)
				return
			}
			req.TabID = tabID
		}

		data, err := queryNetworkData(st, req)
		if err != nil {
			vlogs.Errorf("查询网络记录失败: %v", err)
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "data": data, "error": ""})
	}
}

// activeTabID 通过扩展列出标签页并挑出当前活动标签，用于 tabId 省略时的默认值
func activeTabID(ctx context.Context, hub *agent.Hub) (int, error) {
	res, err := hub.Dispatch(ctx, defaultTimeout, "tabs", nil)
	if err != nil {
		return 0, err
	}
	var tabs []struct {
		TabID  int  `json:"tabId"`
		Active bool `json:"active"`
	}
	if err := json.Unmarshal(res.Data, &tabs); err != nil {
		return 0, errors.New("解析标签页列表失败")
	}
	for _, tab := range tabs {
		if tab.Active {
			return tab.TabID, nil
		}
	}
	if len(tabs) > 0 {
		return tabs[0].TabID, nil
	}
	return 0, errors.New("no active tab")
}

// queryNetworkData 按请求参数查库并组装返回结构（详情 / 普通列表 / 分页列表 / 原始报文分页 / 投影）
func queryNetworkData(st *store.Store, req networkRequest) (any, error) {
	query := store.NetworkQuery{
		TabID:  req.TabID,
		Client: req.Client,
		Method: req.Method,
		Status: req.Status,
		From:   req.From,
		To:     req.To,
		Filter: req.Filter,
		Since:  req.Since,
		PageID: req.PageID,
	}

	// 按 uuid 查单条详情：返回完整请求/响应体
	if req.UUID != "" {
		query.UUID = req.UUID
		records, err := st.ListNetworkRecords(query, 0, 1, true)
		if err != nil {
			return nil, err
		}
		return map[string]any{"total": len(records), "records": records}, nil
	}

	if req.BodyOnly {
		total, err := st.CountNetworkRecords(query)
		if err != nil {
			return nil, err
		}
		outRecords := make([]map[string]any, 0)
		if req.RecordCount > 0 {
			records, err := st.ListNetworkRecords(query, req.RecordStart, req.RecordCount, true)
			if err != nil {
				return nil, err
			}
			for offset, rec := range records {
				outRecords = append(outRecords, map[string]any{
					"index":   req.RecordStart + offset,
					"url":     rec.URL,
					"pageUrl": rec.PageURL,
					"body":    rec.ResBody,
				})
			}
		}
		return map[string]any{"total": total, "records": outRecords}, nil
	}

	if len(req.Pick) > 0 {
		records, err := st.ListNetworkRecords(query, 0, 0, true)
		if err != nil {
			return nil, err
		}
		maxItems := req.Limit
		if maxItems <= 0 {
			maxItems = 5000
		}
		items, skipped, pageURL := pickNetworkRecords(records, req.Path, req.Pick, maxItems)
		return map[string]any{
			"total":   len(items),
			"items":   items,
			"records": len(records),
			"skipped": skipped,
			"pageUrl": pageURL,
		}, nil
	}

	// 后台分页列表模式：按 start_at 倒序分页，不传 tabId 表示全部标签页
	if req.Page > 0 {
		page := req.Page
		if page < 1 {
			page = 1
		}
		pageSize := req.PageSize
		if pageSize <= 0 {
			pageSize = 50
		}
		if pageSize > 200 {
			pageSize = 200
		}
		query.OrderDesc = true
		total, err := st.CountNetworkRecords(query)
		if err != nil {
			return nil, err
		}
		withBody := true
		if req.WithBody != nil {
			withBody = *req.WithBody
		}
		records, err := st.ListNetworkRecords(query, (page-1)*pageSize, pageSize, withBody)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"total": total, "records": records, "page": page, "pageSize": pageSize,
		}, nil
	}

	total, err := st.CountNetworkRecords(query)
	if err != nil {
		return nil, err
	}
	// limit 取最后 N 条，与旧页面缓冲的 slice(-limit) 语义一致
	offset, limit := 0, 0
	if req.Limit > 0 {
		limit = req.Limit
		if total > req.Limit {
			offset = total - req.Limit
		}
	}
	records, err := st.ListNetworkRecords(query, offset, limit, true)
	if err != nil {
		return nil, err
	}
	return map[string]any{"total": total, "records": records}, nil
}
