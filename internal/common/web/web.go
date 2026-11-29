package web

import (
	"regexp"
	"strconv"
	"strings"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"

	"github.com/gin-gonic/gin"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
var colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
var usernamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{2,31}$`)
var codePattern = regexp.MustCompile(`^\d{6}$`)
var roleCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,31}$`)
var md5Pattern = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)

// ParsePathID 路径参数同时接受字符串和数字；解析失败按旧文案返回 1000。
func ParsePathID(c *gin.Context, name string) (int64, bool) {
	raw := c.Param(name)
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		api.Fail(c, appErrors.NewMsg(appErrors.ParamError, "参数 "+name+" 格式不正确，期望类型 Long"))
		return 0, false
	}
	return value, true
}

// ParseQueryID 查询参数里的 ID，空值返回 nil。
func ParseQueryID(c *gin.Context, name string) (*int64, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		api.Fail(c, appErrors.NewMsg(appErrors.ParamError, "参数 "+name+" 格式不正确，期望类型 Long"))
		return nil, false
	}
	return &value, true
}

func ParseQueryInt(c *gin.Context, name string) (*int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		api.Fail(c, appErrors.NewMsg(appErrors.ParamError, "参数 "+name+" 格式不正确，期望类型 Integer"))
		return nil, false
	}
	return &value, true
}

func ParseQueryBool(c *gin.Context, name string) (*bool, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		api.Fail(c, appErrors.NewMsg(appErrors.ParamError, "参数 "+name+" 格式不正确，期望类型 Boolean"))
		return nil, false
	}
	return &value, true
}

func Validate(fail func(message string) bool, checks ...func() string) bool {
	for _, check := range checks {
		if msg := check(); msg != "" {
			return fail(msg)
		}
	}
	return true
}

// Failer 把 gin.Context 适配成 Validate 需要的回调。
func Failer(c *gin.Context) func(string) bool {
	return func(message string) bool { return FailParam(c, message) }
}

func Required(value, message string) string {
	if strings.TrimSpace(value) == "" {
		return message
	}
	return ""
}

func MaxLen(value string, max int, message string) string {
	if len([]rune(value)) > max {
		return message
	}
	return ""
}

func Email(value string) string {
	if value != "" && !emailPattern.MatchString(value) {
		return "邮箱格式不正确"
	}
	return ""
}

func Color(value string) string {
	if value != "" && !colorPattern.MatchString(value) {
		return "颜色格式应为 #RRGGBB"
	}
	return ""
}

func Username(value string) string {
	if value != "" && !usernamePattern.MatchString(value) {
		return "用户名 3-32 位，以字母开头，只能包含字母、数字、下划线"
	}
	return ""
}

func Password(value string) string {
	if value == "" {
		return ""
	}
	runes := []rune(value)
	if len(runes) < 8 || len(runes) > 32 {
		return "密码 8-32 位，至少包含字母和数字"
	}
	hasLetter, hasDigit := false, false
	for _, r := range runes {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			hasLetter = true
		}
		if r >= '0' && r <= '9' {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "密码 8-32 位，至少包含字母和数字"
	}
	return ""
}

func Code(value string) string {
	if value != "" && !codePattern.MatchString(value) {
		return "验证码是 6 位数字"
	}
	return ""
}

func RoleCode(value string) string {
	if value != "" && !roleCodePattern.MatchString(value) {
		return "角色编码只能是大写字母、数字、下划线，且以字母开头"
	}
	return ""
}

func MD5(value string) string {
	if value != "" && !md5Pattern.MatchString(value) {
		return "文件校验值应为 32 位 MD5"
	}
	return ""
}

func EmailPattern() *regexp.Regexp { return emailPattern }

func FailParam(c *gin.Context, message string) bool {
	api.Fail(c, appErrors.NewMsg(appErrors.ParamError, message))
	return false
}

// ParseDateQuery parses an optional YYYY-MM-DD query parameter.
func ParseDateQuery(c *gin.Context, name string) (*api.Date, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	parsed, err := api.ParseDate(raw)
	if err != nil {
		FailParam(c, "参数 "+name+" 格式不正确，期望类型 LocalDate")
		return nil, false
	}
	date := api.Date{Time: parsed}
	return &date, true
}

// ParseDateRangeQuery parses optional fromDate and toDate query parameters.
func ParseDateRangeQuery(c *gin.Context) (*api.Date, *api.Date, bool) {
	from, ok := ParseDateQuery(c, "fromDate")
	if !ok {
		return nil, nil, false
	}
	to, ok := ParseDateQuery(c, "toDate")
	if !ok {
		return nil, nil, false
	}
	return from, to, true
}
