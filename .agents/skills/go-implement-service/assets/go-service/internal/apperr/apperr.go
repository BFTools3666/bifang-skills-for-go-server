// Package apperr 定义跨层复用的稳定 API 错误类型与错误常量。
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// APIError 是贯穿传输层与业务层的统一错误类型。
type APIError struct {
	// Status 是对外返回的 HTTP 状态码。
	Status int
	// Code 是稳定的错误码，同时作为 i18n 词条 key。
	Code string
	// Message 是默认错误消息；为空时由调用方翻译 Code 得到。
	Message string
	// Extra 是附加的结构化错误详情，作为 RFC 9457 扩展成员输出。
	Extra map[string]any
	// Fields 是字段级校验失败明细，输出为 Problem Details 的 errors 数组。
	Fields []FieldViolation
	// noTranslate 表示该错误已带最终文案，不应再经过 i18n 翻译。
	noTranslate bool
}

// Error 实现 error 接口。
func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

// Is 支持 errors.Is 按 Code 比较两个 APIError。
func (e *APIError) Is(target error) bool {
	var other *APIError
	if !errors.As(target, &other) {
		return false
	}
	return e.Code == other.Code && e.Status == other.Status
}

// FieldViolation 描述单个请求字段的校验失败。
type FieldViolation struct {
	// Field 是请求中的字段路径，如 email 或 items.0.name。
	Field string
	// Code 是稳定的字段错误码，如 required、format、length。
	Code string
}

// New 构造一个带状态码与错误码的错误。
func New(status int, code string) *APIError {
	return &APIError{Status: status, Code: code}
}

// WithMessage 复制当前错误并替换默认消息，同时标记为无需翻译。
func (e *APIError) WithMessage(message string, args ...any) *APIError {
	clone := *e
	if len(args) > 0 {
		clone.Message = fmt.Sprintf(message, args...)
	} else {
		clone.Message = message
	}
	clone.noTranslate = true
	return &clone
}

// WithExtra 复制当前错误并附加结构化详情。
func (e *APIError) WithExtra(key string, value any) *APIError {
	clone := *e
	clone.Extra = make(map[string]any, len(e.Extra)+1)
	for k, v := range e.Extra {
		clone.Extra[k] = v
	}
	clone.Extra[key] = value
	return &clone
}

// WithFields 复制当前错误并附加字段级校验明细。
func (e *APIError) WithFields(fields ...FieldViolation) *APIError {
	clone := *e
	clone.Fields = append(append([]FieldViolation(nil), e.Fields...), fields...)
	return &clone
}

// TranslateDisabled 返回该错误是否已禁止再经过 i18n 翻译。
func (e *APIError) TranslateDisabled() bool {
	if e == nil {
		return false
	}
	return e.noTranslate
}

// 通用错误：请求形态、路由与限流相关。
var (
	// ErrBadRequest 表示请求参数不合法。
	ErrBadRequest = New(http.StatusBadRequest, "bad_request")
	// ErrUnauthorized 表示请求缺少有效身份凭据。
	ErrUnauthorized = New(http.StatusUnauthorized, "unauthorized")
	// ErrForbidden 表示当前身份无权执行该操作。
	ErrForbidden = New(http.StatusForbidden, "forbidden")
	// ErrNotFound 表示目标资源不存在。
	ErrNotFound = New(http.StatusNotFound, "not_found")
	// ErrConflict 表示目标资源存在冲突。
	ErrConflict = New(http.StatusConflict, "conflict")
	// ErrUnprocessable 表示请求语义无法被业务规则接受。
	ErrUnprocessable = New(http.StatusUnprocessableEntity, "unprocessable_content")
	// ErrValidationFailed 表示请求字段未通过校验，明细见 Fields。
	ErrValidationFailed = New(http.StatusUnprocessableEntity, "validation_failed")
	// ErrTooManyRequests 表示请求超过限流阈值。
	ErrTooManyRequests = New(http.StatusTooManyRequests, "too_many_requests")
	// ErrServiceUnavailable 表示依赖或服务暂不可用。
	ErrServiceUnavailable = New(http.StatusServiceUnavailable, "service_unavailable")
	// ErrInternal 表示服务端内部错误，不向外部暴露细节。
	ErrInternal = New(http.StatusInternalServerError, "internal_error")
	// ErrRouteNotFound 表示请求的路由不存在。
	ErrRouteNotFound = New(http.StatusNotFound, "route_not_found")
	// ErrMethodNotAllowed 表示请求方法不被该路由支持。
	ErrMethodNotAllowed = New(http.StatusMethodNotAllowed, "method_not_allowed")
	// ErrUnsupportedMediaType 表示请求体类型不受支持。
	ErrUnsupportedMediaType = New(http.StatusUnsupportedMediaType, "unsupported_media_type")
	// ErrPayloadTooLarge 表示请求体超过允许大小。
	ErrPayloadTooLarge = New(http.StatusRequestEntityTooLarge, "payload_too_large")
)

// 认证错误：令牌生命周期与凭据校验相关。
var (
	// ErrTokenMissing 表示请求未携带访问令牌。
	ErrTokenMissing = New(http.StatusUnauthorized, "auth_token_missing")
	// ErrTokenInvalid 表示访问令牌格式或签名不合法。
	ErrTokenInvalid = New(http.StatusUnauthorized, "auth_token_invalid")
	// ErrTokenExpired 表示访问令牌已过期。
	ErrTokenExpired = New(http.StatusUnauthorized, "auth_token_expired")
	// ErrTokenRevoked 表示访问令牌已被撤销。
	ErrTokenRevoked = New(http.StatusUnauthorized, "auth_token_revoked")
	// ErrTokenMalformed 表示访问令牌的结构无法解析。
	ErrTokenMalformed = New(http.StatusUnauthorized, "auth_token_malformed")
	// ErrRefreshInvalid 表示刷新令牌不合法。
	ErrRefreshInvalid = New(http.StatusUnauthorized, "auth_refresh_invalid")
	// ErrRefreshExpired 表示刷新令牌已过期。
	ErrRefreshExpired = New(http.StatusUnauthorized, "auth_refresh_expired")
	// ErrCredentialsInvalid 表示账号或凭据不匹配。
	ErrCredentialsInvalid = New(http.StatusUnauthorized, "auth_credentials_invalid")
	// ErrAccountDisabled 表示账号已被禁用。
	ErrAccountDisabled = New(http.StatusForbidden, "auth_account_disabled")
	// ErrSigningKeyMissing 表示签发密钥缺失。
	ErrSigningKeyMissing = New(http.StatusInternalServerError, "auth_signing_key_missing")
	// ErrIssuerMismatch 表示令牌签发方与当前服务不一致。
	ErrIssuerMismatch = New(http.StatusUnauthorized, "auth_issuer_mismatch")
	// ErrTokenWrongType 表示令牌类型与当前用途不匹配，例如把刷新令牌当访问令牌使用。
	ErrTokenWrongType = New(http.StatusUnauthorized, "auth_token_wrong_type")
	// ErrTokenSignFailed 表示令牌签发过程失败。
	ErrTokenSignFailed = New(http.StatusInternalServerError, "auth_token_sign_failed")
)

// 账号错误：账号资源生命周期相关。
var (
	// ErrAccountNotFound 表示账号不存在。
	ErrAccountNotFound = New(http.StatusNotFound, "account_not_found")
	// ErrAccountExists 表示账号已存在。
	ErrAccountExists = New(http.StatusConflict, "account_exists")
	// ErrAccountPasswordWeak 表示口令强度不足。
	ErrAccountPasswordWeak = New(http.StatusUnprocessableEntity, "account_password_weak")
	// ErrAccountPasswordMismatch 表示原口令校验失败。
	ErrAccountPasswordMismatch = New(http.StatusUnprocessableEntity, "account_password_mismatch")
	// ErrAccountUsernameTaken 表示用户名已被占用。
	ErrAccountUsernameTaken = New(http.StatusConflict, "account_username_taken")
	// ErrAccountProfileLocked 表示账号资料当前不可修改。
	ErrAccountProfileLocked = New(http.StatusConflict, "account_profile_locked")
	// ErrPhoneTaken 表示手机号已被占用。
	ErrPhoneTaken = New(http.StatusConflict, "account_phone_taken")
)

// 验证码错误：一次性凭据的发送、校验与消费相关。
//
// 这一组只在启用用户 API 条件资产后才有发送方；共享核心无条件声明它们，
// 是为了让错误码到 i18n 词条的映射只有一处定义，条件资产不必回头改核心。
var (
	// ErrVerificationDisabled 表示验证码功能已关闭，但接口仍被调用。
	ErrVerificationDisabled = New(http.StatusServiceUnavailable, "verification_disabled")
	// ErrVerificationTargetInvalid 表示接收目标格式不正确。
	ErrVerificationTargetInvalid = New(http.StatusBadRequest, "verification_target_invalid")
	// ErrVerificationTargetMissing 表示按目标类型取不到对应的接收目标。
	ErrVerificationTargetMissing = New(http.StatusBadRequest, "verification_target_missing")
	// ErrVerificationTargetNotRegistered 表示接收目标未绑定任何账号。
	ErrVerificationTargetNotRegistered = New(http.StatusNotFound, "verification_target_not_registered")
	// ErrVerificationSceneUnsupported 表示不支持的验证码场景。
	ErrVerificationSceneUnsupported = New(http.StatusBadRequest, "verification_scene_unsupported")
	// ErrVerificationCodeRequired 表示未提供验证码。
	ErrVerificationCodeRequired = New(http.StatusBadRequest, "verification_code_required")
	// ErrVerificationCodeInvalid 表示验证码不正确。
	ErrVerificationCodeInvalid = New(http.StatusBadRequest, "verification_code_invalid")
	// ErrVerificationCodeExpired 表示验证码已过期。
	ErrVerificationCodeExpired = New(http.StatusBadRequest, "verification_code_expired")
	// ErrVerificationCodeConsumed 表示验证码已被使用。
	ErrVerificationCodeConsumed = New(http.StatusBadRequest, "verification_code_consumed")
	// ErrVerificationAttemptsExceeded 表示校验失败次数超限。
	ErrVerificationAttemptsExceeded = New(http.StatusTooManyRequests, "verification_code_attempts_exceeded")
	// ErrVerificationTooFrequent 表示发送过于频繁。
	ErrVerificationTooFrequent = New(http.StatusTooManyRequests, "verification_code_too_frequent")
	// ErrVerificationDailyLimit 表示当日发送次数超限。
	ErrVerificationDailyLimit = New(http.StatusTooManyRequests, "verification_code_daily_limit")
	// ErrVerificationChannelUnavailable 表示发送通道未接入。
	ErrVerificationChannelUnavailable = New(http.StatusServiceUnavailable, "verification_channel_unavailable")
	// ErrVerificationSendFailed 表示验证码发送失败。
	ErrVerificationSendFailed = New(http.StatusInternalServerError, "verification_send_failed")
	// ErrVerificationGenerateFailed 表示验证码生成失败。
	ErrVerificationGenerateFailed = New(http.StatusInternalServerError, "verification_code_generate_failed")
	// ErrVerificationSaveFailed 表示验证码保存失败。
	ErrVerificationSaveFailed = New(http.StatusInternalServerError, "verification_code_save_failed")
)

// 组织错误：组织资源生命周期相关。
var (
	// ErrOrgNotFound 表示组织不存在。
	ErrOrgNotFound = New(http.StatusNotFound, "org_not_found")
	// ErrOrgMemberExists 表示成员已在组织中。
	ErrOrgMemberExists = New(http.StatusConflict, "org_member_exists")
)

// 校验错误：请求字段级校验相关。
var (
	// ErrFieldRequired 表示必填字段缺失。
	ErrFieldRequired = New(http.StatusUnprocessableEntity, "validate_required")
	// ErrFieldFormat 表示字段格式不合法。
	ErrFieldFormat = New(http.StatusUnprocessableEntity, "validate_format")
	// ErrFieldLength 表示字段长度不合法。
	ErrFieldLength = New(http.StatusUnprocessableEntity, "validate_length")
)
