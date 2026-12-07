// Package response 按 HTTP 语义与 RFC 9457 写出 REST 响应。
//
// 成功响应直接返回资源本身；列表返回 items 与分页字段并附带 RFC 8288 Link 头；
// 错误返回 application/problem+json。请求 ID 由 X-Request-Id 响应头携带，
// 错误体额外保留 request_id 扩展成员便于排查。
package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"project_id/internal/apperr"
	"project_id/internal/pkg/contextx"
	"project_id/internal/pkg/i18n"
	"project_id/internal/pkg/query"
)

// ProblemContentType 是 RFC 9457 错误响应的媒体类型。
const ProblemContentType = "application/problem+json"

// Problem 是 RFC 9457 Problem Details 响应体。
type Problem struct {
	// Type 是问题类型 URI；本服务以 code 区分问题，统一为 about:blank。
	Type string `json:"type"`
	// Title 是 HTTP 状态的标准短语。
	Title string `json:"title"`
	// Status 是 HTTP 状态码。
	Status int `json:"status"`
	// Detail 是面向用户、按请求语言翻译的说明。
	Detail string `json:"detail,omitempty"`
	// Instance 是出错请求的路径。
	Instance string `json:"instance,omitempty"`
	// Code 是稳定的机器可读错误码（扩展成员）。
	Code string `json:"code"`
	// RequestID 是本次请求的追踪 ID（扩展成员）。
	RequestID string `json:"request_id,omitempty"`
	// Errors 是字段级校验明细（扩展成员）。
	Errors []FieldProblem `json:"errors,omitempty"`
	// Extensions 是其余扩展成员，与标准成员同级输出。
	Extensions map[string]any `json:"-"`
}

// FieldProblem 是单个字段的校验失败。
type FieldProblem struct {
	// Pointer 是指向请求体字段的 JSON Pointer（RFC 6901）。
	Pointer string `json:"pointer"`
	// Code 是稳定的字段错误码。
	Code string `json:"code"`
	// Detail 是按请求语言翻译的说明。
	Detail string `json:"detail"`
}

// MarshalJSON 把扩展成员与标准成员平铺输出，标准成员优先。
func (p Problem) MarshalJSON() ([]byte, error) {
	type plain Problem
	raw, err := json.Marshal(plain(p))
	if err != nil || len(p.Extensions) == 0 {
		return raw, err
	}
	merged := map[string]any{}
	if err := json.Unmarshal(raw, &merged); err != nil {
		return nil, err
	}
	for key, value := range p.Extensions {
		if _, exists := merged[key]; !exists {
			merged[key] = value
		}
	}
	return json.Marshal(merged)
}

// PageBody 是页码分页列表。
type PageBody[T any] struct {
	// Items 是当前页数据。
	Items []T `json:"items"`
	// Page 是当前页码，从 1 开始。
	Page int `json:"page"`
	// PageSize 是每页条数。
	PageSize int `json:"page_size"`
	// TotalSize 是满足条件的总条数。
	TotalSize int64 `json:"total_size"`
	// TotalPages 是总页数。
	TotalPages int64 `json:"total_pages"`
}

// CursorBody 是游标分页列表。
type CursorBody[T any] struct {
	// Items 是当前页数据。
	Items []T `json:"items"`
	// PageSize 是每页条数。
	PageSize int `json:"page_size"`
	// NextPageToken 是下一页令牌；没有下一页时省略。
	NextPageToken string `json:"next_page_token,omitempty"`
}

// OK 以 200 返回资源本身。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

// Created 以 201 返回新建资源，location 非空时写入 Location 头。
func Created(c *gin.Context, location string, data any) {
	if location != "" {
		c.Header("Location", location)
	}
	c.JSON(http.StatusCreated, data)
}

// NoContent 以 204 结束请求，不写响应体。
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Page 返回页码分页列表，并写出 first/prev/next/last 链接。
func Page[T any](c *gin.Context, page query.Page, total int64, items []T) {
	if items == nil {
		items = []T{}
	}
	info := query.NewOffsetPageInfo(page, total)
	links := []string{pageLink(c, "first", 1)}
	if info.HasPreviousPage {
		links = append(links, pageLink(c, "prev", info.Page-1))
	}
	if info.HasNextPage {
		links = append(links, pageLink(c, "next", info.Page+1))
	}
	if info.TotalPages > 0 {
		links = append(links, pageLink(c, "last", int(info.TotalPages)))
	}
	c.Header("Link", strings.Join(links, ", "))
	c.JSON(http.StatusOK, PageBody[T]{Items: items, Page: info.Page, PageSize: info.PageSize, TotalSize: info.TotalCount, TotalPages: info.TotalPages})
}

// Cursor 返回游标分页列表；nextPageToken 非空时写出 next 链接。
func Cursor[T any](c *gin.Context, cursor query.Cursor, items []T, nextPageToken string) {
	cursor.Normalize()
	if items == nil {
		items = []T{}
	}
	if nextPageToken != "" {
		c.Header("Link", link(c, "next", map[string]string{"page_token": nextPageToken}))
	}
	c.JSON(http.StatusOK, CursorBody[T]{Items: items, PageSize: cursor.PageSize, NextPageToken: nextPageToken})
}

// pageLink 生成指向指定页码的链接。
func pageLink(c *gin.Context, rel string, page int) string {
	return link(c, rel, map[string]string{"page": strconv.Itoa(page)})
}

// link 基于当前请求 URI 替换查询参数，生成 RFC 8288 链接值。
func link(c *gin.Context, rel string, values map[string]string) string {
	target := *c.Request.URL
	params := target.Query()
	for key, value := range values {
		params.Set(key, value)
	}
	target.RawQuery = params.Encode()
	return "<" + (&url.URL{Path: target.Path, RawQuery: target.RawQuery}).String() + `>; rel="` + rel + `"`
}

// Fail 把错误写成 Problem Details 响应。
func Fail(c *gin.Context, err error) {
	status, problem := Render(c, err)
	writeProblemHeaders(c, problem)
	c.JSON(status, problem)
}

// Abort 写出 Problem Details 响应并中止后续处理器。
func Abort(c *gin.Context, err error) {
	status, problem := Render(c, err)
	writeProblemHeaders(c, problem)
	c.AbortWithStatusJSON(status, problem)
}

// Resolve 把任意 error 归一化为 APIError；无法识别时归为内部错误。
func Resolve(err error) *apperr.APIError {
	var target *apperr.APIError
	if errors.As(err, &target) {
		return target
	}
	if err == nil {
		return apperr.ErrInternal
	}
	return apperr.ErrInternal.WithMessage("%s", err.Error())
}

// Render 把任意错误翻译为当前语言的状态码与 Problem Details。
func Render(c *gin.Context, err error) (int, Problem) {
	apiErr := Resolve(err)
	locale := contextx.Locale(c.Request.Context())
	detail := apiErr.Message
	if detail == "" || !apiErr.TranslateDisabled() {
		detail = i18n.T(locale, apiErr.Code)
	}
	problem := Problem{
		Type:       "about:blank",
		Title:      http.StatusText(apiErr.Status),
		Status:     apiErr.Status,
		Detail:     detail,
		Instance:   c.Request.URL.Path,
		Code:       apiErr.Code,
		RequestID:  contextx.RequestID(c.Request.Context()),
		Extensions: apiErr.Extra,
	}
	for _, field := range apiErr.Fields {
		problem.Errors = append(problem.Errors, FieldProblem{
			Pointer: FieldPointer(field.Field),
			Code:    field.Code,
			Detail:  i18n.T(locale, "validate_"+field.Code),
		})
	}
	return apiErr.Status, problem
}

// FieldPointer 把 a.b.0 形式的字段路径转换为 JSON Pointer #/a/b/0。
func FieldPointer(field string) string {
	if field == "" {
		return "#"
	}
	segments := strings.Split(field, ".")
	for index, segment := range segments {
		segments[index] = strings.ReplaceAll(strings.ReplaceAll(segment, "~", "~0"), "/", "~1")
	}
	return "#/" + strings.Join(segments, "/")
}

// writeProblemHeaders 写出 Problem Details 媒体类型与状态码要求的响应头。
func writeProblemHeaders(c *gin.Context, problem Problem) {
	c.Header("Content-Type", ProblemContentType)
	if problem.Status == http.StatusUnauthorized {
		// RFC 6750：携带了无效令牌时声明 invalid_token，缺少令牌时只声明方案。
		challenge := "Bearer"
		if strings.HasPrefix(problem.Code, "auth_token_") && problem.Code != "auth_token_missing" {
			challenge += ` error="invalid_token"`
		}
		c.Header("WWW-Authenticate", challenge)
	}
	if problem.Status == http.StatusTooManyRequests || problem.Status == http.StatusServiceUnavailable {
		if retry, ok := problem.Extensions["retry_after"]; ok {
			c.Header("Retry-After", strings.TrimSpace(toString(retry)))
		}
	}
}

// toString 把扩展成员中的重试秒数转为头部取值。
func toString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	default:
		raw, _ := json.Marshal(typed)
		return string(raw)
	}
}
