package system

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"fms-go/internal/common/actor"
	"fms-go/internal/common/api"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var sensitiveJSON = regexp.MustCompile(`(?i)("(?:password|passwd|pwd|token|authorization|apiKey|gotifyToken|secret|oldPassword|newPassword)"\s*:\s*)"[^"]*"`)
var sensitiveQuery = regexp.MustCompile(`(?i)(password|passwd|pwd|token|secret|idcard|id_no|mobile|phone)=([^&\s]*)`)

// OperationLog 自动记录 /api/v1 下的写操作；日志失败绝不影响业务。
func OperationLog(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method
		if !shouldAudit(method, path) {
			c.Next()
			return
		}
		summary := requestSummary(c)
		start := time.Now()
		c.Next()
		if c.Writer.Status() == http.StatusUnauthorized || c.Writer.Status() == http.StatusForbidden {
			return
		}
		ctx := c.Request.Context()
		if _, ok := tenant.FromContext(ctx); !ok {
			return
		}
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Warn("写入操作日志失败", "panic", recovered)
			}
		}()
		biz := api.BizErrorFrom(c)
		success := int8(1)
		var errorMessage *string
		if biz != nil {
			success = 0
			message := truncate(biz.Message, 500)
			errorMessage = &message
		}
		userID := actorID(ctx)
		var username *string
		if userID > 0 {
			var users []model.SysUser
			if err := db.WithContext(tenant.WithIgnore(ctx)).Where("id = ?", userID).Limit(1).Find(&users).Error; err == nil && len(users) > 0 {
				value := users[0].Username
				username = &value
			}
		}
		duration := int(time.Since(start).Milliseconds())
		if duration > 2147483647 {
			duration = 2147483647
		}
		row := model.SysOperationLog{
			UserID: positivePtr(userID), Username: username,
			Module: moduleName(path), Action: actionName(method, path),
			Method: method, Path: truncate(path, 255), IP: truncatePtr(clientIP(c), 45),
			UserAgent: truncatePtr(c.GetHeader("User-Agent"), 500), RequestSummary: summary,
			Success: success, ErrorMessage: errorMessage, DurationMS: duration, OperTime: time.Now(),
		}
		if err := db.WithContext(ctx).Create(&row).Error; err != nil {
			slog.Warn("写入操作日志失败", "error", err.Error())
		}
	}
}

func shouldAudit(method, path string) bool {
	if method != http.MethodPost && method != http.MethodPut && method != http.MethodDelete {
		return false
	}
	if !strings.HasPrefix(path, "/api/v1/") {
		return false
	}
	if strings.HasPrefix(path, "/api/v1/auth/") || path == "/api/v1/health" {
		return false
	}
	return true
}

func requestSummary(c *gin.Context) *string {
	if strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/") {
		return nil
	}
	result := map[string]any{}
	if query := c.Request.URL.RawQuery; query != "" {
		result["query"] = sensitiveQuery.ReplaceAllString(query, "$1=***")
	}
	if strings.Contains(c.GetHeader("Content-Type"), "application/json") && c.Request.Body != nil {
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1024*1024+1))
		if err == nil {
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
			if len(body) <= 1024*1024 {
				text := sensitiveJSON.ReplaceAllString(string(body), `$1"***"`)
				result["body"] = json.RawMessage(text)
			}
		}
	}
	if len(result) == 0 {
		return nil
	}
	data, err := json.Marshal(result)
	if err != nil {
		return nil
	}
	value := truncate(string(data), 1000)
	return &value
}

func moduleName(path string) string {
	switch {
	case strings.HasPrefix(path, "/api/v1/asset/attachments/uploads"):
		return "附件分片上传"
	case strings.HasPrefix(path, "/api/v1/asset/attachments"):
		return "附件"
	case strings.HasPrefix(path, "/api/v1/asset/items"):
		return "资产台账"
	case strings.HasPrefix(path, "/api/v1/asset/categories"):
		return "资产分类"
	case strings.HasPrefix(path, "/api/v1/asset/locations"):
		return "存放位置"
	case strings.HasPrefix(path, "/api/v1/bill/items"):
		return "周期账单"
	case strings.HasPrefix(path, "/api/v1/bill/payments"):
		return "账单缴费记录"
	case strings.HasPrefix(path, "/api/v1/calendar"):
		return "日程任务"
	case strings.HasPrefix(path, "/api/v1/notes"):
		return "记事本"
	case strings.HasPrefix(path, "/api/v1/medical/members"):
		return "健康档案"
	case strings.HasPrefix(path, "/api/v1/medical/visits"):
		return "就诊记录"
	case strings.HasPrefix(path, "/api/v1/medical/expenses"):
		return "医疗消费"
	case strings.HasPrefix(path, "/api/v1/medical/body"):
		return "身材管理"
	case strings.HasPrefix(path, "/api/v1/relay/revenues"):
		return "站点收入"
	case strings.HasPrefix(path, "/api/v1/relay/checkins"):
		return "签到奖励"
	case strings.HasPrefix(path, "/api/v1/relay/costs"):
		return "运营成本"
	case strings.HasPrefix(path, "/api/v1/relay"):
		return "中转充值"
	case strings.HasPrefix(path, "/api/v1/shopping"):
		return "购物清单"
	case strings.HasPrefix(path, "/api/v1/subscription/items"):
		return "会员订阅"
	case strings.HasPrefix(path, "/api/v1/subscription/payments"):
		return "订阅费用"
	case strings.HasPrefix(path, "/api/v1/system/logs"):
		return "操作日志"
	case strings.HasPrefix(path, "/api/v1/system/dict"):
		return "字典管理"
	case strings.HasPrefix(path, "/api/v1/system/mail"):
		return "邮件配置"
	case strings.HasPrefix(path, "/api/v1/system/notifications"):
		return "通知提醒"
	case strings.HasPrefix(path, "/api/v1/system/inbox"):
		return "通知中心"
	case strings.HasPrefix(path, "/api/v1/system/reminders"):
		return "自定义提醒"
	case strings.HasPrefix(path, "/api/v1/system/recycle"):
		return "回收站"
	case strings.HasPrefix(path, "/api/v1/system/backup"):
		return "数据备份"
	case strings.HasPrefix(path, "/api/v1/tenant/members"):
		return "成员管理"
	case strings.HasPrefix(path, "/api/v1/tenant/roles"), strings.HasPrefix(path, "/api/v1/tenant/permissions"):
		return "角色权限"
	case strings.HasPrefix(path, "/api/v1/tenant/invites"):
		return "成员邀请"
	default:
		return "其他"
	}
}

func actionName(method, path string) string {
	switch {
	case strings.HasPrefix(path, "/api/v1/system/recycle") && strings.Contains(path, "/restore"):
		return "恢复"
	case strings.HasPrefix(path, "/api/v1/system/recycle") && method == http.MethodDelete:
		return "彻底删除"
	case strings.Contains(path, "/renew"):
		return "续费"
	case strings.Contains(path, "/status"):
		return "变更状态"
	case strings.Contains(path, "/members/") && strings.Contains(path, "/roles"):
		return "调整角色"
	case strings.Contains(path, "/test"):
		return "测试"
	case strings.Contains(path, "/invites/") && method == http.MethodDelete:
		return "撤销"
	case strings.HasPrefix(path, "/api/v1/tenant/roles") && method == http.MethodDelete:
		return "删除"
	case strings.HasPrefix(path, "/api/v1/tenant/roles") && method == http.MethodPut:
		return "修改"
	case method == http.MethodPost:
		return "新增"
	case method == http.MethodPut:
		return "修改"
	case method == http.MethodDelete:
		return "删除"
	default:
		return method
	}
}

func actorID(ctx context.Context) int64 {
	return actor.UserID(ctx)
}

func clientIP(c *gin.Context) string {
	forwarded := c.GetHeader("X-Forwarded-For")
	if strings.TrimSpace(forwarded) != "" {
		if comma := strings.Index(forwarded, ","); comma > 0 {
			return strings.TrimSpace(forwarded[:comma])
		}
		return strings.TrimSpace(forwarded)
	}
	return c.ClientIP()
}

func truncate(value string, max int) string {
	if len([]rune(value)) <= max {
		return value
	}
	runes := []rune(value)
	return string(runes[:max])
}

func truncatePtr(value string, max int) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := truncate(value, max)
	return &v
}

func positivePtr(value int64) *int64 {
	if value <= 0 {
		return nil
	}
	return &value
}
