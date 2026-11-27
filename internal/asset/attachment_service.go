package asset

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"io"
	"log/slog"
	"mime/multipart"
	"strings"

	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"
	"fms-go/internal/platform/storage"

	"gorm.io/gorm"
)

type AttachmentService struct {
	db      *gorm.DB
	items   *ItemService
	storage *storage.Manager
}

func NewAttachmentService(db *gorm.DB, items *ItemService, storageMgr *storage.Manager) *AttachmentService {
	return &AttachmentService{db: db, items: items, storage: storageMgr}
}

func (s *AttachmentService) List(ctx context.Context, query AttachmentQueryDTO, session *cauth.Session) ([]AttachmentVO, error) {
	bizType, err := NormalizeBizType(query.BizType)
	if err != nil {
		return nil, err
	}
	if _, err := s.items.Detail(ctx, int64(query.BizID), session); err != nil {
		return nil, err
	}
	var rows []model.AssetAttachment
	if err := s.db.WithContext(ctx).Where("biz_type = ? AND biz_id = ?", bizType, int64(query.BizID)).
		Order("sort ASC").Order("create_time DESC").Order("id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]AttachmentVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, s.toVO(ctx, row))
	}
	return out, nil
}

func (s *AttachmentService) Upload(ctx context.Context, bizType string, bizID int64, file multipart.File,
	header *multipart.FileHeader, session *cauth.Session) (int64, error) {
	normalized, err := NormalizeBizType(bizType)
	if err != nil {
		return 0, err
	}
	if _, err := s.items.Detail(ctx, bizID, session); err != nil {
		return 0, err
	}
	if file == nil || header == nil || header.Size <= 0 {
		return 0, appErrors.New(appErrors.AttachmentFileEmpty)
	}
	if header.Size > s.storage.MaxSize() {
		return 0, appErrors.New(appErrors.AttachmentFileTooLarge)
	}
	originalName := CleanFileName(header.Filename)
	extension := extensionOf(originalName)
	if !allowedExtension(extension, s.storage.AllowedExtensions()) {
		return 0, appErrors.New(appErrors.AttachmentFileTypeInvalid)
	}
	contentType := strings.TrimSpace(header.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	port, err := s.storage.ForWrite()
	if err != nil {
		return 0, err
	}
	key := buildObjectKey(tenantID(session), normalized, bizID, extension)
	digest := md5.New()
	reader := io.TeeReader(file, digest)
	if err := port.Put(ctx, key, reader, header.Size, contentType); err != nil {
		safeDelete(ctx, port, key)
		return 0, err
	}
	attachment := model.AssetAttachment{
		BizType: normalized, BizID: bizID, FileName: originalName, FileKey: key,
		FileSize: header.Size, ContentType: &contentType, FileMD5: strPtr(hex.EncodeToString(digest.Sum(nil))),
		Sort: 0, StorageProvider: port.Provider(), Bucket: strPtr(port.Bucket()),
	}
	if err := s.db.WithContext(ctx).Create(&attachment).Error; err != nil {
		safeDelete(ctx, port, key)
		return 0, err
	}
	return attachment.ID, nil
}

func (s *AttachmentService) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	var rows []model.AssetAttachment
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return appErrors.New(appErrors.AttachmentNotFound)
	}
	attachment := rows[0]
	if _, err := s.items.Detail(ctx, attachment.BizID, session); err != nil {
		return err
	}
	var refs int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AssetAttachment{}).Where("id = ?", id).
			Update("deleted", 1).Error; err != nil {
			return err
		}
		return tx.Model(&model.AssetAttachment{}).
			Where("file_key = ? AND storage_provider = ? AND id <> ?",
				attachment.FileKey, attachment.StorageProvider, id).Count(&refs).Error
	})
	if err != nil {
		return err
	}
	if refs > 0 {
		return nil
	}
	port, err := s.storage.ForProvider(attachment.StorageProvider)
	if err != nil {
		return nil
	}
	if err := port.Delete(ctx, attachment.FileKey); err != nil {
		slog.Warn("附件对象删除失败", "key", attachment.FileKey, "error", err.Error())
	}
	return nil
}

func (s *AttachmentService) toVO(ctx context.Context, row model.AssetAttachment) AttachmentVO {
	var urlValue, downloadURL *string
	if port, err := s.storage.ForProvider(row.StorageProvider); err == nil {
		if u, err := port.PresignedURL(ctx, row.FileKey, s.storage.URLTTL(), ""); err == nil {
			urlValue = &u
		}
		if u, err := port.PresignedURL(ctx, row.FileKey, s.storage.URLTTL(), row.FileName); err == nil {
			downloadURL = &u
		}
	}
	return AttachmentVO{
		ID: apiID(row.ID), BizType: row.BizType, BizID: apiID(row.BizID), FileName: row.FileName,
		FileSize: row.FileSize, ContentType: row.ContentType, FileMD5: row.FileMD5,
		StorageProvider: row.StorageProvider, URL: urlValue, DownloadURL: downloadURL,
		CreateTime: apiTime(row.CreateTime),
	}
}

func safeDelete(ctx context.Context, port storage.Port, key string) {
	if err := port.Delete(ctx, key); err != nil {
		slog.Warn("回滚附件对象失败", "key", key, "error", err.Error())
	}
}
