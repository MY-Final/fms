package search

import (
	"strings"

	"fms-go/internal/common/api"
)

type Item struct {
	Module      string `json:"module"`
	ModuleLabel string `json:"moduleLabel"`
	ID          api.ID `json:"id"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle,omitempty"`
	URL         string `json:"url"`
}

func NormalizeLimit(limit int) int {
	if limit <= 0 {
		return 5
	}
	if limit > 10 {
		return 10
	}
	return limit
}

// EscapeLike 转义 LIKE 通配符 %、_ 与转义符 !，配合 ESCAPE '!' 使用。
func EscapeLike(s string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
}
