// 浏览器网络记录数据访问：页面上报的 fetch/XHR 请求响应落库与查询
// 时间字段统一 13 位毫秒时间戳；uuid 唯一键用于上报幂等
package store

import (
	"encoding/json"
	"strings"
	"time"
)

const networkRecordsSchema = `
CREATE TABLE IF NOT EXISTS browser_network_records (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  uuid TEXT NOT NULL UNIQUE,
  client TEXT NOT NULL DEFAULT '',
  tab_id INTEGER NOT NULL DEFAULT 0,
  page_id TEXT NOT NULL DEFAULT '',
  seq INTEGER NOT NULL DEFAULT 0,
  kind TEXT NOT NULL DEFAULT '',
  method TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  page_url TEXT NOT NULL DEFAULT '',
  start_at INTEGER NOT NULL DEFAULT 0,
  received_at INTEGER NOT NULL DEFAULT 0,
  duration_ms INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 0,
  status_text TEXT NOT NULL DEFAULT '',
  req_headers TEXT NOT NULL DEFAULT '{}',
  req_body TEXT NOT NULL DEFAULT '',
  res_headers TEXT NOT NULL DEFAULT '{}',
  res_body TEXT NOT NULL DEFAULT '',
  error TEXT NOT NULL DEFAULT ''
);`

const networkRecordsIndexes = `CREATE INDEX IF NOT EXISTS idx_network_tab_start ON browser_network_records(tab_id, start_at);
CREATE INDEX IF NOT EXISTS idx_network_page_seq ON browser_network_records(page_id, seq);`

// NetworkRecord 一条页面网络请求记录
type NetworkRecord struct {
	ID          int64             `json:"id"`
	UUID        string            `json:"uuid"`
	Client      string            `json:"client"`
	TabID       int               `json:"tabId"`
	PageID      string            `json:"pageId"`
	Seq         int               `json:"seq"`
	Kind        string            `json:"kind"`
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	PageURL     string            `json:"pageUrl"`
	StartAt     int64             `json:"startAt"`
	ReceivedAt  int64             `json:"receivedAt"`
	DurationMs  int64             `json:"durationMs"`
	Status      int               `json:"status"`
	StatusText  string            `json:"statusText"`
	ReqHeaders  map[string]string `json:"reqHeaders"`
	ReqBody     string            `json:"reqBody"`
	ReqBodySize int64             `json:"reqBodySize"`
	ResHeaders  map[string]string `json:"resHeaders"`
	ResBody     string            `json:"resBody"`
	ResBodySize int64             `json:"resBodySize"`
	Error       string            `json:"error"`
}

// NetworkQuery 查询条件：TabID 为 0 不限；Filter 为 URL 子串；Since 按前端记录时间过滤；
// Client 为空不限；ReceivedSince 按服务端入库时间过滤（跨机器时钟不可靠时用）；
// Method/Status/From/To/UUID 供后台查询使用，OrderDesc 控制倒序（默认按请求顺序升序）
type NetworkQuery struct {
	TabID         int
	Client        string
	Method        string
	Status        *int
	Filter        string
	Since         int64
	ReceivedSince int64
	PageID        string
	UUID          string
	From          int64
	To            int64
	OrderDesc     bool
}

// ensureNetworkSchema 建表建索引，由 Open 调用
func (s *Store) ensureNetworkSchema() error {
	if _, err := s.db.Exec(networkRecordsSchema); err != nil {
		return err
	}
	for _, stmt := range strings.Split(networkRecordsIndexes, ";\n") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// InsertNetworkRecord 写入一条记录；uuid 重复时忽略，保证重试上报幂等
func (s *Store) InsertNetworkRecord(rec NetworkRecord) error {
	reqHeaders := marshalHeaders(rec.ReqHeaders)
	resHeaders := marshalHeaders(rec.ResHeaders)
	if rec.ReceivedAt == 0 {
		rec.ReceivedAt = time.Now().UnixMilli()
	}
	_, err := s.db.Exec(`INSERT INTO browser_network_records
		(uuid, client, tab_id, page_id, seq, kind, method, url, page_url, start_at, received_at,
		 duration_ms, status, status_text, req_headers, req_body, res_headers, res_body, error)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(uuid) DO NOTHING`,
		rec.UUID, rec.Client, rec.TabID, rec.PageID, rec.Seq, rec.Kind, rec.Method, rec.URL,
		rec.PageURL, rec.StartAt, rec.ReceivedAt, rec.DurationMs, rec.Status, rec.StatusText,
		reqHeaders, rec.ReqBody, resHeaders, rec.ResBody, rec.Error)
	return err
}

// marshalHeaders 请求/响应头统一存 JSON 文本，空值存 {}
func marshalHeaders(headers map[string]string) string {
	if len(headers) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(headers)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// unmarshalHeaders 把库里的 JSON 文本还原成对象，解析失败给空对象
func unmarshalHeaders(text string) map[string]string {
	out := map[string]string{}
	if strings.TrimSpace(text) == "" {
		return out
	}
	_ = json.Unmarshal([]byte(text), &out)
	return out
}

// buildNetworkWhere 按查询条件拼 WHERE 与参数
func buildNetworkWhere(q NetworkQuery) (string, []any) {
	conds := []string{"1=1"}
	args := make([]any, 0, 8)
	if q.TabID > 0 {
		conds = append(conds, "tab_id = ?")
		args = append(args, q.TabID)
	}
	if q.Client != "" {
		conds = append(conds, "client = ?")
		args = append(args, q.Client)
	}
	if q.Method != "" {
		conds = append(conds, "method = ?")
		args = append(args, strings.ToUpper(q.Method))
	}
	if q.Status != nil {
		conds = append(conds, "status = ?")
		args = append(args, *q.Status)
	}
	if q.Filter != "" {
		// 用 instr 做子串匹配，避免 LIKE 通配符转义问题
		conds = append(conds, "instr(url, ?) > 0")
		args = append(args, q.Filter)
	}
	if q.Since > 0 {
		conds = append(conds, "start_at >= ?")
		args = append(args, q.Since)
	}
	if q.ReceivedSince > 0 {
		conds = append(conds, "received_at >= ?")
		args = append(args, q.ReceivedSince)
	}
	if q.PageID != "" {
		conds = append(conds, "page_id = ?")
		args = append(args, q.PageID)
	}
	if q.UUID != "" {
		conds = append(conds, "uuid = ?")
		args = append(args, q.UUID)
	}
	if q.From > 0 {
		conds = append(conds, "start_at >= ?")
		args = append(args, q.From)
	}
	if q.To > 0 {
		conds = append(conds, "start_at <= ?")
		args = append(args, q.To)
	}
	return strings.Join(conds, " AND "), args
}

// CountNetworkRecords 返回满足条件的记录总数
func (s *Store) CountNetworkRecords(q NetworkQuery) (int, error) {
	where, args := buildNetworkWhere(q)
	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM browser_network_records WHERE "+where, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

// ListNetworkRecords 按前端记录顺序返回记录
// offset/limit 为切片分页，limit<=0 表示不限；withBody 为 false 时不取 req_body/res_body 大字段，
// 但仍返回它们的字符长度（reqBodySize/resBodySize）
// 排序：默认 start_at 升序，同时间按页面内 seq、再按入库 id；OrderDesc 为 true 时倒序（后台列表用）
func (s *Store) ListNetworkRecords(q NetworkQuery, offset, limit int, withBody bool) ([]NetworkRecord, error) {
	where, args := buildNetworkWhere(q)
	reqBodyColumn := "req_body"
	resBodyColumn := "res_body"
	if !withBody {
		reqBodyColumn = "'' AS req_body"
		resBodyColumn = "'' AS res_body"
	}
	order := "start_at ASC, seq ASC, id ASC"
	if q.OrderDesc {
		order = "start_at DESC, seq DESC, id DESC"
	}
	query := `SELECT id, uuid, client, tab_id, page_id, seq, kind, method, url, page_url,
		start_at, received_at, duration_ms, status, status_text, req_headers, ` +
		reqBodyColumn + `, length(req_body) AS req_body_size, res_headers, ` +
		resBodyColumn + `, length(res_body) AS res_body_size, error
		FROM browser_network_records WHERE ` + where + ` ORDER BY ` + order
	if limit > 0 {
		query += " LIMIT ? OFFSET ?"
		args = append(args, limit, offset)
	} else if offset > 0 {
		query += " LIMIT -1 OFFSET ?"
		args = append(args, offset)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]NetworkRecord, 0)
	for rows.Next() {
		var rec NetworkRecord
		var reqHeaders, resHeaders string
		if err := rows.Scan(&rec.ID, &rec.UUID, &rec.Client, &rec.TabID, &rec.PageID, &rec.Seq,
			&rec.Kind, &rec.Method, &rec.URL, &rec.PageURL, &rec.StartAt, &rec.ReceivedAt,
			&rec.DurationMs, &rec.Status, &rec.StatusText, &reqHeaders, &rec.ReqBody, &rec.ReqBodySize,
			&resHeaders, &rec.ResBody, &rec.ResBodySize, &rec.Error); err != nil {
			return nil, err
		}
		rec.ReqHeaders = unmarshalHeaders(reqHeaders)
		rec.ResHeaders = unmarshalHeaders(resHeaders)
		list = append(list, rec)
	}
	return list, rows.Err()
}

// DeleteNetworkRecord 删除单条网络记录，返回删除行数
func (s *Store) DeleteNetworkRecord(id int64) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM browser_network_records WHERE id = ?`, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteAllNetworkRecords 删除全部网络记录，返回删除行数
func (s *Store) DeleteAllNetworkRecords() (int64, error) {
	res, err := s.db.Exec(`DELETE FROM browser_network_records`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
