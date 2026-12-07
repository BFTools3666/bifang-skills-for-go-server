package query

import "testing"

// TestPageNormalizeAppliesBounds 验证页码与条数的默认值和上界。
func TestPageNormalizeAppliesBounds(t *testing.T) {
	page := Page{Page: 0, PageSize: 0}
	page.Normalize()
	if page.Page != DefaultPage || page.PageSize != DefaultPageSize {
		t.Fatalf("缺省值不正确：%+v", page)
	}
	page = Page{Page: MaxPage + 1, PageSize: MaxPageSize + 1}
	page.Normalize()
	if page.Page != MaxPage || page.PageSize != MaxPageSize {
		t.Fatalf("上界不正确：%+v", page)
	}
	if offset := (Page{Page: 3, PageSize: 20}).Offset(); offset != 40 {
		t.Fatalf("偏移量应为 40，实际 %d", offset)
	}
}

// TestCursorNormalizeAppliesBounds 验证游标请求的条数收敛。
func TestCursorNormalizeAppliesBounds(t *testing.T) {
	cursor := Cursor{PageSize: 500, PageToken: " token "}
	cursor.Normalize()
	if cursor.PageSize != MaxPageSize || cursor.PageToken != "token" {
		t.Fatalf("游标请求收敛不正确：%+v", cursor)
	}
}

// TestParseOrderByFollowsAIP132 验证多字段排序、方向与白名单。
func TestParseOrderByFollowsAIP132(t *testing.T) {
	orders, err := ParseOrderBy("created_at desc, name", []string{"created_at", "name"})
	if err != nil {
		t.Fatalf("合法排序被拒绝：%v", err)
	}
	if clause := OrderClause(orders, "id"); clause != "created_at DESC, name ASC" {
		t.Fatalf("排序子句不正确：%s", clause)
	}
	for _, expression := range []string{"name; drop table", "secret", "name sideways", "name asc desc"} {
		if _, err := ParseOrderBy(expression, []string{"name"}); err == nil {
			t.Fatalf("非法排序未被拒绝：%s", expression)
		}
	}
	if clause := OrderClause(nil, "id"); clause != "id ASC" {
		t.Fatalf("默认排序不正确：%s", clause)
	}
	if clause := OrderClause(nil, "id; drop"); clause != "" {
		t.Fatalf("不安全的默认列应被忽略：%s", clause)
	}
}

// TestPageTokenRoundTrip 验证游标令牌可往返且拒绝篡改。
func TestPageTokenRoundTrip(t *testing.T) {
	type position struct {
		ID string `json:"id"`
	}
	token, err := EncodePageToken(position{ID: "42"})
	if err != nil {
		t.Fatalf("编码失败：%v", err)
	}
	var decoded position
	if err := DecodePageToken(token, &decoded); err != nil || decoded.ID != "42" {
		t.Fatalf("解码结果不正确：%+v %v", decoded, err)
	}
	if err := DecodePageToken("!!", &decoded); err == nil {
		t.Fatal("非法令牌未被拒绝")
	}
}

// TestOffsetPageInfoComputesNeighbours 验证页码分页元信息的总页数与相邻页标记。
func TestOffsetPageInfoComputesNeighbours(t *testing.T) {
	info := NewOffsetPageInfo(Page{Page: 2, PageSize: 2}, 5)
	if info.TotalPages != 3 || !info.HasNextPage || !info.HasPreviousPage || info.TotalCount != 5 {
		t.Fatalf("分页元信息不正确：%+v", info)
	}
	if empty := NewOffsetPageInfo(Page{}, 0); empty.TotalPages != 0 || empty.HasNextPage || empty.HasPreviousPage {
		t.Fatalf("空集合元信息不正确：%+v", empty)
	}
}

// TestCursorFromRelayAppliesBounds 验证 Relay 参数转换与条数上界。
func TestCursorFromRelayAppliesBounds(t *testing.T) {
	first, after := 500, "token"
	cursor := CursorFromRelay(&first, &after)
	if cursor.PageSize != MaxPageSize || cursor.PageToken != "token" {
		t.Fatalf("Relay 参数转换不正确：%+v", cursor)
	}
	if fallback := CursorFromRelay(nil, nil); fallback.PageSize != DefaultPageSize || fallback.PageToken != "" {
		t.Fatalf("缺省 Relay 参数不正确：%+v", fallback)
	}
}
