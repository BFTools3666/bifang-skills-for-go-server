// Package constant 保存跨层复用的常量。
package constant

const (
	// RequestIDHeader 是请求追踪标识的请求头与响应头名称。
	RequestIDHeader = "X-Request-Id"
	// ContentLanguageHeader 是响应语言标识头名称。
	ContentLanguageHeader = "Content-Language"
	// HeaderAuthorization 是标准鉴权请求头名称，只认 `Authorization: Bearer <token>`。
	HeaderAuthorization = "Authorization"
)
