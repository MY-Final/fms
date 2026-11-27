package api

import (
	"fmt"
	"strings"
	"time"
)

const (
	DateTimeLayout = "2006-01-02 15:04:05"
	DateLayout     = "2006-01-02"
	TimeLayout     = "15:04:05"
)

// Time 对应 LocalDateTime：输出 yyyy-MM-dd HH:mm:ss，接受同格式与 ISO 格式。
type Time struct{ time.Time }

func NewTime(t time.Time) Time { return Time{t} }

func (t Time) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte(`null`), nil
	}
	return []byte(`"` + t.Format(DateTimeLayout) + `"`), nil
}

func (t *Time) UnmarshalJSON(data []byte) error {
	text := strings.Trim(strings.TrimSpace(string(data)), `"`)
	if text == "" || text == "null" {
		t.Time = time.Time{}
		return nil
	}
	parsed, err := ParseDateTime(text)
	if err != nil {
		return err
	}
	t.Time = parsed
	return nil
}

func ParseDateTime(text string) (time.Time, error) {
	layouts := []string{
		DateTimeLayout,
		"2006-01-02 15:04:05.000",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z07:00",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("时间格式不正确: %s", text)
}

// Date 对应 LocalDate：输出 yyyy-MM-dd。
type Date struct{ time.Time }

func NewDate(t time.Time) Date { return Date{t} }

func DateOf(y int, m time.Month, d int) Date {
	return Date{time.Date(y, m, d, 0, 0, 0, 0, time.Local)}
}

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte(`null`), nil
	}
	return []byte(`"` + d.Format(DateLayout) + `"`), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	text := strings.Trim(strings.TrimSpace(string(data)), `"`)
	if text == "" || text == "null" {
		d.Time = time.Time{}
		return nil
	}
	parsed, err := ParseDate(text)
	if err != nil {
		return err
	}
	d.Time = parsed
	return nil
}

func ParseDate(text string) (time.Time, error) {
	layouts := []string{DateLayout, "2006-01-02T15:04:05Z07:00", time.RFC3339}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.Local), nil
		}
	}
	return time.Time{}, fmt.Errorf("日期格式不正确: %s", text)
}

// DatePtr / TimePtr 便于表达可空字段。
func DatePtr(t time.Time) *Date { d := Date{t}; return &d }
func TimePtr(t time.Time) *Time { v := Time{t}; return &v }
func StrPtr(s string) *string   { return &s }
func BoolPtr(b bool) *bool      { return &b }
