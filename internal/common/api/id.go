package api

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ID 对应 Java 的包装类型 Long：JSON 永远输出字符串，输入同时接受字符串和数字。
// 计数类字段（total/current/size/pages/count）不使用该类型，保持数字。
type ID int64

func (id ID) Int64() int64   { return int64(id) }
func (id ID) String() string { return strconv.FormatInt(int64(id), 10) }

func (id ID) MarshalJSON() ([]byte, error) {
	return []byte(`"` + strconv.FormatInt(int64(id), 10) + `"`), nil
}

func (id *ID) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "" || text == "null" {
		*id = 0
		return nil
	}
	text = strings.Trim(text, `"`)
	if text == "" {
		*id = 0
		return nil
	}
	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		*id = ID(n)
		return nil
	}
	if f, err := strconv.ParseFloat(text, 64); err == nil {
		*id = ID(int64(f))
		return nil
	}
	return fmt.Errorf("invalid id: %s", string(data))
}

func (id ID) Value() (driver.Value, error) { return int64(id), nil }
func (id *ID) Scan(value any) error {
	switch v := value.(type) {
	case int64:
		*id = ID(v)
	case []byte:
		n, err := strconv.ParseInt(string(v), 10, 64)
		if err != nil {
			return err
		}
		*id = ID(n)
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return err
		}
		*id = ID(n)
	case nil:
		*id = 0
	default:
		return fmt.Errorf("cannot scan %T into ID", value)
	}
	return nil
}

func IDPtr(v ID) *ID { return &v }

// RawJSON 用于把任意结构体原样下发给前端（保留 null 字段语义）。
func RawJSON(v any) json.RawMessage {
	if v == nil {
		return json.RawMessage("null")
	}
	buf := &bytes.Buffer{}
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return json.RawMessage("null")
	}
	return bytes.TrimRight(buf.Bytes(), "\n")
}
