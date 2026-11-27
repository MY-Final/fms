package api

import (
	"strconv"
	"time"

	"fms-go/internal/common/errors"

	"github.com/gin-gonic/gin"
)

const MaxPageSize int64 = 200

// PageQuery 对应旧 PageQuery：current 默认 1、size 默认 20、上限 200。
type PageQuery struct {
	Current int64
	Size    int64
}

func (p PageQuery) Offset() int64 { return (p.Current - 1) * p.Size }

// PageResult 对应旧 PageResult：计数保持数字，records 永远为数组。
type PageResult[T any] struct {
	Records []T   `json:"records"`
	Total   int64 `json:"total"`
	Current int64 `json:"current"`
	Size    int64 `json:"size"`
	Pages   int64 `json:"pages"`
}

func NewPageResult[T any](records []T, total, current, size int64) PageResult[T] {
	if records == nil {
		records = []T{}
	}
	if total < 0 {
		total = 0
	}
	if current <= 0 {
		current = 1
	}
	if size < 0 {
		size = 0
	}
	var pages int64
	if size > 0 && total > 0 {
		pages = (total-1)/size + 1
	}
	return PageResult[T]{Records: records, Total: total, Current: current, Size: size, Pages: pages}
}

// ParsePage 读取分页参数，校验失败时按旧文案返回 code=1000。
func ParsePage(c *gin.Context) (PageQuery, bool) {
	page := PageQuery{Current: 1, Size: 20}
	if raw := c.Query("current"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			Fail(c, errors.NewMsg(errors.ParamError, "参数 current 格式不正确，期望类型 long"))
			return page, false
		}
		page.Current = value
	}
	if raw := c.Query("size"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			Fail(c, errors.NewMsg(errors.ParamError, "参数 size 格式不正确，期望类型 long"))
			return page, false
		}
		page.Size = value
	}
	if page.Current < 1 {
		Fail(c, errors.NewMsg(errors.ParamError, "页码不能小于 1"))
		return page, false
	}
	if page.Size < 1 {
		Fail(c, errors.NewMsg(errors.ParamError, "每页条数不能小于 1"))
		return page, false
	}
	if page.Size > MaxPageSize {
		Fail(c, errors.NewMsg(errors.ParamError, "每页最多查询 200 条"))
		return page, false
	}
	return page, true
}

func nowMillis() int64 { return time.Now().UnixMilli() }
