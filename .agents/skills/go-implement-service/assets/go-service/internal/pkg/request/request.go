// Package request 提供请求绑定与字段校验的翻译支持。
package request

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"project_id/internal/apperr"
)

// usernamePattern 约束用户名字符集与长度。
var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

var (
	// registerOnce 保证自定义校验规则只注册一次。
	registerOnce sync.Once
	// passwordLetterPattern 要求口令至少包含一个字母。
	passwordLetterPattern = regexp.MustCompile(`[A-Za-z]`)
	// passwordDigitPattern 要求口令至少包含一个数字。
	passwordDigitPattern = regexp.MustCompile(`[0-9]`)
)

// Bind 解析并校验请求体，失败时直接 panic 统一错误。
func Bind(c *gin.Context, target any) {
	if err := c.ShouldBindJSON(target); err != nil {
		panic(translate(err))
	}
}

// BindQuery 解析并校验查询参数，失败时直接 panic 统一错误。
func BindQuery(c *gin.Context, target any) {
	if err := c.ShouldBindQuery(target); err != nil {
		panic(translate(err))
	}
}

// BindURI 解析并校验路径参数，失败时直接 panic 统一错误。
func BindURI(c *gin.Context, target any) {
	if err := c.ShouldBindUri(target); err != nil {
		panic(translate(err))
	}
}

// RegisterValidation 注册自定义校验规则，并把字段错误映射到 json 标签名。
func RegisterValidation() {
	registerOnce.Do(func() {
		engine, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			return
		}
		engine.RegisterTagNameFunc(func(field reflect.StructField) string {
			name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
			if name == "" || name == "-" {
				return field.Name
			}
			return name
		})
		_ = engine.RegisterValidation("username", func(level validator.FieldLevel) bool {
			return usernamePattern.MatchString(level.Field().String())
		})
		_ = engine.RegisterValidation("password", func(level validator.FieldLevel) bool {
			value := level.Field().String()
			if len(value) < 8 || len(value) > 64 {
				return false
			}
			return passwordLetterPattern.MatchString(value) && passwordDigitPattern.MatchString(value)
		})
	})
}

// translate 把绑定或校验错误翻译为统一 API 错误：字段校验失败返回 422 与逐字段明细，
// 其余无法解析的请求返回 400。
func translate(err error) error {
	var validationErrors validator.ValidationErrors
	if ok := errors.As(err, &validationErrors); ok {
		fields := make([]apperr.FieldViolation, 0, len(validationErrors))
		for _, fieldError := range validationErrors {
			fields = append(fields, apperr.FieldViolation{Field: fieldPath(fieldError), Code: fieldCode(fieldError.Tag())})
		}
		return apperr.ErrValidationFailed.WithFields(fields...)
	}
	return apperr.ErrBadRequest
}

// fieldPath 去掉校验命名空间里的根结构体名，得到按 JSON 名称拼接的字段路径。
func fieldPath(fieldError validator.FieldError) string {
	namespace := fieldError.Namespace()
	if _, rest, found := strings.Cut(namespace, "."); found {
		return strings.NewReplacer("[", ".", "]", "").Replace(rest)
	}
	return fieldError.Field()
}

// fieldCode 把校验标签映射为稳定的字段错误码。
func fieldCode(tag string) string {
	switch tag {
	case "required", "username", "password", "email", "url", "oneof":
		return tag
	case "min", "max", "len":
		return "length"
	case "numeric", "number":
		return "number"
	default:
		return "format"
	}
}
