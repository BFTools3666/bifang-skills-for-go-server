package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"project_id/internal/apperr"
	"project_id/internal/pkg/contextx"
	"project_id/internal/pkg/i18n"
	"project_id/internal/pkg/query"
)

// newTestContext 构造带请求 ID 与语言的测试上下文。
func newTestContext(t *testing.T, target string, locale string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if err := i18n.Setup([]string{"zh-CN", "en-US"}, "zh-CN"); err != nil {
		t.Fatalf("初始化多语言失败：%v", err)
	}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	ctx := contextx.SetRequestID(c.Request.Context(), "test-request-id")
	ctx = contextx.SetLocale(ctx, locale)
	c.Request = c.Request.WithContext(ctx)
	return c, recorder
}

// decode 把响应体解析为通用 JSON 对象。
func decode(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("响应体不是 JSON 对象：%v", err)
	}
	return payload
}

// TestSuccessWritesTheBareResource 验证成功响应直接返回资源与 201/204 语义。
func TestSuccessWritesTheBareResource(t *testing.T) {
	c, recorder := newTestContext(t, "/", i18n.DefaultLocale)
	OK(c, map[string]string{"name": "demo"})
	if recorder.Code != http.StatusOK || decode(t, recorder)["name"] != "demo" {
		t.Fatalf("OK 响应不正确：%d %s", recorder.Code, recorder.Body.String())
	}

	c, recorder = newTestContext(t, "/", i18n.DefaultLocale)
	Created(c, "/api/v1/items/1", map[string]string{"id": "1"})
	if recorder.Code != http.StatusCreated || recorder.Header().Get("Location") != "/api/v1/items/1" {
		t.Fatalf("Created 响应不正确：%d %v", recorder.Code, recorder.Header())
	}

	c, recorder = newTestContext(t, "/", i18n.DefaultLocale)
	NoContent(c)
	c.Writer.WriteHeaderNow()
	if recorder.Code != http.StatusNoContent || recorder.Body.Len() != 0 {
		t.Fatalf("NoContent 应为空体 204：%d %q", recorder.Code, recorder.Body.String())
	}
}

// TestPageWritesItemsTotalsAndLinks 验证页码分页字段与 RFC 8288 链接。
func TestPageWritesItemsTotalsAndLinks(t *testing.T) {
	c, recorder := newTestContext(t, "/api/v1/items?page=2&page_size=2&q=x", i18n.DefaultLocale)
	Page(c, query.Page{Page: 2, PageSize: 2}, 5, []string{"c", "d"})
	payload := decode(t, recorder)
	if payload["page"] != float64(2) || payload["page_size"] != float64(2) || payload["total_size"] != float64(5) || payload["total_pages"] != float64(3) {
		t.Fatalf("分页字段不正确：%v", payload)
	}
	link := recorder.Header().Get("Link")
	for _, expected := range []string{`page=1&page_size=2&q=x>; rel="first"`, `page=1&page_size=2&q=x>; rel="prev"`, `page=3&page_size=2&q=x>; rel="next"`, `page=3&page_size=2&q=x>; rel="last"`} {
		if !strings.Contains(link, expected) {
			t.Fatalf("Link 缺少 %s：%s", expected, link)
		}
	}

	c, recorder = newTestContext(t, "/api/v1/items", i18n.DefaultLocale)
	Page[string](c, query.Page{}, 0, nil)
	if items, ok := decode(t, recorder)["items"].([]any); !ok || len(items) != 0 {
		t.Fatalf("空列表必须输出 []：%s", recorder.Body.String())
	}
}

// TestCursorWritesNextTokenOnlyWhenMoreRemain 验证游标分页字段与 next 链接。
func TestCursorWritesNextTokenOnlyWhenMoreRemain(t *testing.T) {
	c, recorder := newTestContext(t, "/api/v1/items?page_size=2", i18n.DefaultLocale)
	Cursor(c, query.Cursor{PageSize: 2}, []string{"a", "b"}, "next-token")
	payload := decode(t, recorder)
	if payload["next_page_token"] != "next-token" || !strings.Contains(recorder.Header().Get("Link"), `page_token=next-token>; rel="next"`) {
		t.Fatalf("游标分页不正确：%v %v", payload, recorder.Header())
	}

	c, recorder = newTestContext(t, "/api/v1/items", i18n.DefaultLocale)
	Cursor(c, query.Cursor{}, []string{"z"}, "")
	if _, exists := decode(t, recorder)["next_page_token"]; exists || recorder.Header().Get("Link") != "" {
		t.Fatalf("最后一页不应带 next：%s", recorder.Body.String())
	}
}

// TestAbortWritesProblemDetails 验证 RFC 9457 字段、翻译、扩展成员与相关响应头。
func TestAbortWritesProblemDetails(t *testing.T) {
	c, recorder := newTestContext(t, "/api/v1/auth/profile", "en-US")
	Abort(c, apperr.ErrTokenExpired.WithExtra("scheme", "Bearer"))
	if recorder.Code != http.StatusUnauthorized || recorder.Header().Get("Content-Type") != ProblemContentType {
		t.Fatalf("状态或媒体类型不正确：%d %s", recorder.Code, recorder.Header().Get("Content-Type"))
	}
	if recorder.Header().Get("WWW-Authenticate") != `Bearer error="invalid_token"` {
		t.Fatalf("WWW-Authenticate 不正确：%s", recorder.Header().Get("WWW-Authenticate"))
	}
	payload := decode(t, recorder)
	expected := map[string]any{
		"type": "about:blank", "title": "Unauthorized", "status": float64(401), "detail": "Access token has expired",
		"instance": "/api/v1/auth/profile", "code": "auth_token_expired", "request_id": "test-request-id", "scheme": "Bearer",
	}
	for key, value := range expected {
		if payload[key] != value {
			t.Fatalf("%s 应为 %v，实际 %v", key, value, payload[key])
		}
	}

	c, recorder = newTestContext(t, "/api/v1/auth/register", i18n.DefaultLocale)
	Abort(c, apperr.ErrValidationFailed.WithFields(apperr.FieldViolation{Field: "profile.email", Code: "email"}))
	fields := decode(t, recorder)["errors"].([]any)
	first := fields[0].(map[string]any)
	if recorder.Code != http.StatusUnprocessableEntity || first["pointer"] != "#/profile/email" || first["code"] != "email" || first["detail"] != "邮箱格式不合法" {
		t.Fatalf("字段明细不正确：%d %v", recorder.Code, first)
	}

	c, recorder = newTestContext(t, "/", i18n.DefaultLocale)
	Abort(c, apperr.ErrTooManyRequests.WithExtra("retry_after", 30))
	if recorder.Header().Get("Retry-After") != "30" {
		t.Fatalf("429 应带 Retry-After：%v", recorder.Header())
	}
}

// TestResolveFallsBackToInternalError 验证未知错误统一归为内部错误。
func TestResolveFallsBackToInternalError(t *testing.T) {
	if resolved := Resolve(errors.New("boom")); resolved.Code != apperr.ErrInternal.Code {
		t.Fatalf("未知错误应归为内部错误：%s", resolved.Code)
	}
	if resolved := Resolve(nil); resolved != apperr.ErrInternal {
		t.Fatal("nil 应归为内部错误")
	}
}
