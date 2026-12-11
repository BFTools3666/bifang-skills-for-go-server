// Package query 提供页码分页、游标分页与排序的通用请求契约。
//
// 参数命名遵循 Google AIP-158 / AIP-132 的语义，键名按接口约定使用 camelCase：pageSize、pageToken、orderBy；
// 页码分页额外使用 page（从 1 开始）。
package query

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const (
	// DefaultPage 是未指定时使用的默认页码。
	DefaultPage = 1
	// DefaultPageSize 是未指定时使用的默认每页条数。
	DefaultPageSize = 20
	// MaxPageSize 是每页条数的上界，超出时收敛到上界。
	MaxPageSize = 100
	// MaxPage 是页码的上界。
	MaxPage = 1_000_000
	// maxPageTokenBytes 是游标令牌的长度上界。
	maxPageTokenBytes = 1024
)

// safeColumn 只允许字母、数字、下划线及点分隔的列名。
var safeColumn = regexp.MustCompile(`^[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)*$`)

// Order 是一个排序字段。
type Order struct {
	// Column 是排序列名。
	Column string
	// Desc 表示降序。
	Desc bool
}

// Page 是页码分页请求：?page=1&pageSize=20&orderBy=created_at desc。
type Page struct {
	// Page 是当前页码，从 1 开始。
	Page int `form:"page" json:"page"`
	// PageSize 是每页条数。
	PageSize int `form:"pageSize" json:"pageSize"`
	// OrderBy 是 AIP-132 排序表达式，如 "created_at desc,name"。
	OrderBy string `form:"orderBy" json:"orderBy"`
}

// Normalize 把缺省或越界的页码与条数收敛到合法范围。
func (p *Page) Normalize() {
	if p.Page < 1 {
		p.Page = DefaultPage
	}
	if p.Page > MaxPage {
		p.Page = MaxPage
	}
	p.PageSize = normalizeSize(p.PageSize)
	p.OrderBy = strings.TrimSpace(p.OrderBy)
}

// Offset 返回当前页的起始偏移量。
func (p Page) Offset() int {
	page, size := p.Page, normalizeSize(p.PageSize)
	if page < 1 {
		page = DefaultPage
	}
	return (page - 1) * size
}

// Cursor 是游标分页请求：?pageSize=20&pageToken=<opaque>。
type Cursor struct {
	// PageSize 是每页条数。
	PageSize int `form:"pageSize" json:"pageSize"`
	// PageToken 是上一页响应的 nextPageToken，首页为空。
	PageToken string `form:"pageToken" json:"pageToken"`
	// OrderBy 是 AIP-132 排序表达式，翻页期间必须与首页一致。
	OrderBy string `form:"orderBy" json:"orderBy"`
}

// Normalize 把缺省或越界的条数收敛到合法范围。
func (c *Cursor) Normalize() {
	c.PageSize = normalizeSize(c.PageSize)
	c.PageToken = strings.TrimSpace(c.PageToken)
	c.OrderBy = strings.TrimSpace(c.OrderBy)
}

// normalizeSize 把条数收敛到 [1, MaxPageSize]，缺省时取默认值。
func normalizeSize(size int) int {
	if size < 1 {
		return DefaultPageSize
	}
	if size > MaxPageSize {
		return MaxPageSize
	}
	return size
}

// ParseOrderBy 按 AIP-132 解析排序表达式，并只接受白名单内的列名。
func ParseOrderBy(expression string, columns []string) ([]Order, error) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return nil, nil
	}
	allowed := make(map[string]struct{}, len(columns))
	for _, column := range columns {
		allowed[column] = struct{}{}
	}
	parts := strings.Split(expression, ",")
	orders := make([]Order, 0, len(parts))
	for _, part := range parts {
		fields := strings.Fields(part)
		if len(fields) == 0 || len(fields) > 2 {
			return nil, fmt.Errorf("query: 排序表达式不合法：%s", expression)
		}
		column := fields[0]
		if !safeColumn.MatchString(column) {
			return nil, fmt.Errorf("query: 排序列名不合法：%s", column)
		}
		if _, ok := allowed[column]; !ok {
			return nil, fmt.Errorf("query: 排序列名不在允许集合内：%s", column)
		}
		desc := false
		if len(fields) == 2 {
			switch strings.ToLower(fields[1]) {
			case "asc":
			case "desc":
				desc = true
			default:
				return nil, fmt.Errorf("query: 排序方向不合法：%s", fields[1])
			}
		}
		orders = append(orders, Order{Column: column, Desc: desc})
	}
	return orders, nil
}

// OrderClause 把已校验的排序字段渲染为 SQL 排序子句；为空时使用默认列升序。
func OrderClause(orders []Order, defaultColumn string) string {
	if len(orders) == 0 {
		if defaultColumn == "" || !safeColumn.MatchString(defaultColumn) {
			return ""
		}
		return defaultColumn + " ASC"
	}
	clauses := make([]string, 0, len(orders))
	for _, order := range orders {
		direction := " ASC"
		if order.Desc {
			direction = " DESC"
		}
		clauses = append(clauses, order.Column+direction)
	}
	return strings.Join(clauses, ", ")
}

// EncodePageToken 把游标位置编码为不透明令牌；令牌不是安全凭据，服务端解码后仍需校验。
func EncodePageToken(position any) (string, error) {
	raw, err := json.Marshal(position)
	if err != nil {
		return "", fmt.Errorf("query: 编码游标失败：%w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// DecodePageToken 解码 EncodePageToken 生成的令牌。
func DecodePageToken(token string, position any) error {
	if len(token) > maxPageTokenBytes {
		return fmt.Errorf("query: 游标令牌过长")
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return fmt.Errorf("query: 游标令牌不合法：%w", err)
	}
	if err := json.Unmarshal(raw, position); err != nil {
		return fmt.Errorf("query: 游标令牌不合法：%w", err)
	}
	return nil
}

// OffsetPageInfo 是页码分页的元信息；GraphQL 的 OffsetPageInfo 类型直接映射到它。
type OffsetPageInfo struct {
	// Page 是当前页码。
	Page int `json:"page"`
	// PageSize 是每页条数。
	PageSize int `json:"pageSize"`
	// TotalCount 是满足条件的总条数。
	TotalCount int64 `json:"totalCount"`
	// TotalPages 是总页数。
	TotalPages int64 `json:"totalPages"`
	// HasNextPage 表示存在下一页。
	HasNextPage bool `json:"hasNextPage"`
	// HasPreviousPage 表示存在上一页。
	HasPreviousPage bool `json:"hasPreviousPage"`
}

// NewOffsetPageInfo 按规范化后的页码与总数计算分页元信息。
func NewOffsetPageInfo(page Page, total int64) OffsetPageInfo {
	page.Normalize()
	if total < 0 {
		total = 0
	}
	pages := (total + int64(page.PageSize) - 1) / int64(page.PageSize)
	return OffsetPageInfo{
		Page:            page.Page,
		PageSize:        page.PageSize,
		TotalCount:      total,
		TotalPages:      pages,
		HasNextPage:     int64(page.Page) < pages,
		HasPreviousPage: page.Page > 1,
	}
}

// PageInfo 是 Relay Cursor Connections 规范的分页元信息；GraphQL 的 PageInfo 类型直接映射到它。
type PageInfo struct {
	// HasNextPage 表示 endCursor 之后还有数据。
	HasNextPage bool `json:"hasNextPage"`
	// HasPreviousPage 表示 startCursor 之前还有数据。
	HasPreviousPage bool `json:"hasPreviousPage"`
	// StartCursor 是本页第一条边的游标。
	StartCursor *string `json:"startCursor"`
	// EndCursor 是本页最后一条边的游标。
	EndCursor *string `json:"endCursor"`
}

// CursorFromRelay 把 Relay 的 first/after 参数转换为游标分页请求。
func CursorFromRelay(first *int, after *string) Cursor {
	cursor := Cursor{}
	if first != nil {
		cursor.PageSize = *first
	}
	if after != nil {
		cursor.PageToken = *after
	}
	cursor.Normalize()
	return cursor
}
