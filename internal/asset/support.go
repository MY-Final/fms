package asset

import (
	"crypto/rand"
	"encoding/hex"
	"path"
	"strings"
	"time"
	"unicode"

	"github.com/mozillazg/go-pinyin"
)

const BizAssetItem = "ASSET_ITEM"

var allowedKinds = map[string]bool{"DURABLE": true, "CONSUMABLE": true}
var allowedStatuses = map[string]bool{
	"IN_USE": true, "IDLE": true, "LENT": true, "REPAIRING": true,
	"SOLD": true, "SCRAPPED": true, "LOST": true, "DEPLETED": true,
}

func validKind(kind string) bool     { return allowedKinds[kind] }
func validStatus(status string) bool { return allowedStatuses[status] }

// FullPinyin / Initials 与旧 PinyinUtils 一致：只保留字母和数字，多音字取第一个读音。
func FullPinyin(text string) string { return convertPinyin(text, false) }
func Initials(text string) string   { return convertPinyin(text, true) }

func convertPinyin(text string, firstOnly bool) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	args := pinyin.NewArgs()
	args.Style = pinyin.Normal
	var builder strings.Builder
	for _, r := range text {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		syllables := pinyin.SinglePinyin(r, args)
		if len(syllables) > 0 {
			if firstOnly {
				builder.WriteRune(rune(syllables[0][0]))
			} else {
				builder.WriteString(syllables[0])
			}
			continue
		}
		builder.WriteRune(unicode.ToLower(r))
	}
	return builder.String()
}

func NormalizeBizType(bizType string) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(bizType))
	if value != BizAssetItem {
		return "", appErrorAttachmentBizType()
	}
	return value, nil
}

func CleanFileName(original string) string {
	name := strings.ReplaceAll(original, "\\", "/")
	name = path.Base(name)
	if name == "." || name == "/" {
		name = "file"
	}
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" {
		name = "file"
	}
	runes := []rune(name)
	if len(runes) > 200 {
		name = string(runes[:200])
	}
	return name
}

func extensionOf(fileName string) string {
	dot := strings.LastIndex(fileName, ".")
	if dot < 0 || dot == len(fileName)-1 {
		return ""
	}
	return strings.ToLower(fileName[dot+1:])
}

func allowedExtension(ext string, allowed []string) bool {
	if ext == "" {
		return false
	}
	for _, item := range allowed {
		if strings.EqualFold(strings.TrimSpace(item), ext) {
			return true
		}
	}
	return false
}

func buildObjectKey(tenantID int64, bizType string, bizID int64, extension string) string {
	month := time.Now().Format("200601")
	suffix := ""
	if extension != "" {
		suffix = "." + extension
	}
	return "tenant/" + itoa64(tenantID) + "/" + strings.ToLower(bizType) + "/" + itoa64(bizID) +
		"/" + month + "/" + randomID() + suffix
}

func buildPartPrefix(tenantID int64, bizType string, bizID int64, token string) string {
	return "tenant/" + itoa64(tenantID) + "/" + strings.ToLower(bizType) + "/" + itoa64(bizID) + "/uploads/" + token
}

func randomID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "fallback" + itoa64(time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func itoa64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
