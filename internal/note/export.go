package note

import (
	"context"
	"strings"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/export"
	"fms-go/internal/model"
)

var noteExportHeaders = []string{
	"标题", "内容", "置顶", "创建时间", "更新时间",
}

func (s *Service) Export(ctx context.Context, keyword string, session *cauth.Session) ([]string, [][]string, error) {
	q := s.scoped(ctx, session)
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > export.MaxExportRows {
		return nil, nil, appErrors.NewMsg(appErrors.ParamError, "导出记录超过 50000 行，请缩小筛选范围")
	}

	var items []model.NoteItem
	if err := q.Order("pinned DESC, update_time DESC, id DESC").Limit(export.MaxExportRows).Find(&items).Error; err != nil {
		return nil, nil, err
	}

	rows := make([][]string, 0, len(items))
	for _, it := range items {
		pinned := "否"
		if it.Pinned == 1 {
			pinned = "是"
		}
		content := ""
		if it.Content != nil {
			content = *it.Content
		}
		rows = append(rows, []string{
			it.Title,
			content,
			pinned,
			it.CreateTime.Format("2006-01-02 15:04:05"),
			it.UpdateTime.Format("2006-01-02 15:04:05"),
		})
	}
	return noteExportHeaders, rows, nil
}
