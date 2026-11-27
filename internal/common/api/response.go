package api

import (
	"encoding/json"
	"net/http"

	"fms-go/internal/common/errors"
	"fms-go/internal/common/trace"

	"github.com/gin-gonic/gin"
)

// Result 是统一响应体，字段顺序与旧后端保持一致。
type Result struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	Timestamp int64  `json:"timestamp"`
	TraceID   string `json:"traceId"`
}

func newResult(c *gin.Context, code int, message string, data any) Result {
	return Result{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: nowMillis(),
		TraceID:   trace.FromGin(c),
	}
}

// OK 输出成功响应；data 为 nil 时保持 JSON null。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, newResult(c, errors.Success.Code, errors.Success.Message, data))
}

// Fail 输出业务失败响应；HTTP 状态码只对未登录 401 / 无权限 403 / 资源不存在 404 特殊处理。
func Fail(c *gin.Context, err error) {
	biz := AsBiz(err)
	c.Set(bizErrorKey, biz)
	status := http.StatusOK
	switch biz.Code {
	case errors.Unauthorized.Code:
		status = http.StatusUnauthorized
	case errors.Forbidden.Code:
		status = http.StatusForbidden
	case errors.ResourceNotFound.Code:
		status = http.StatusNotFound
	}
	c.JSON(status, newResult(c, biz.Code, biz.Message, biz.Data))
}

func FailCode(c *gin.Context, code errors.ErrorCode, message string) {
	Fail(c, errors.NewMsg(code, message))
}

const bizErrorKey = "fmsBizError"

// BizErrorFrom 返回当前请求的业务错误（如果有），供操作日志中间件使用。
func BizErrorFrom(c *gin.Context) *errors.BizError {
	if value, ok := c.Get(bizErrorKey); ok {
		if biz, ok := value.(*errors.BizError); ok {
			return biz
		}
	}
	return nil
}

// AsBiz 把任意错误收敛为 BizError；非业务异常绝不把内部细节返回给前端。
func AsBiz(err error) *errors.BizError {
	if err == nil {
		return errors.New(errors.SystemError)
	}
	if biz, ok := err.(*errors.BizError); ok {
		return biz
	}
	trace.LogError("unexpected error", err)
	return errors.New(errors.SystemError)
}

// BindJSON 解析请求体；解析失败统一按参数错误返回。
func BindJSON(c *gin.Context, dst any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.UseNumber()
	if err := decoder.Decode(dst); err != nil {
		Fail(c, errors.NewMsg(errors.ParamError, "请求体格式错误"))
		return false
	}
	return true
}
