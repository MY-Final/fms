package asset

import (
	"context"
	"log/slog"
	"mime/multipart"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"
	"fms-go/internal/platform/storage"

	"gorm.io/gorm"
)

const (
	sessionUploading = "UPLOADING"
	sessionCompleted = "COMPLETED"
	sessionAborted   = "ABORTED"
	maxParts         = 10000
	minPartSize      = 5 * 1024 * 1024
)

type UploadService struct {
	db      *gorm.DB
	items   *ItemService
	storage *storage.Manager
}

func NewUploadService(db *gorm.DB, items *ItemService, storageMgr *storage.Manager) *UploadService {
	return &UploadService{db: db, items: items, storage: storageMgr}
}

func (s *UploadService) Init(ctx context.Context, dto UploadInitDTO, session *cauth.Session) (UploadInitVO, error) {
	bizType, err := NormalizeBizType(dto.BizType)
	if err != nil {
		return UploadInitVO{}, err
	}
	if _, err := s.items.Detail(ctx, int64(dto.BizID), session); err != nil {
		return UploadInitVO{}, err
	}
	fileName := CleanFileName(dto.FileName)
	extension := extensionOf(fileName)
	if dto.FileSize <= 0 {
		return UploadInitVO{}, appErrors.New(appErrors.AttachmentFileEmpty)
	}
	if dto.FileSize > s.storage.MaxSize() {
		return UploadInitVO{}, appErrors.New(appErrors.AttachmentFileTooLarge)
	}
	if !allowedExtension(extension, s.storage.AllowedExtensions()) {
		return UploadInitVO{}, appErrors.New(appErrors.AttachmentFileTypeInvalid)
	}
	if strings.TrimSpace(fileName) == "" {
		return UploadInitVO{}, appErrors.New(appErrors.AttachmentFileEmpty)
	}
	md5Value := strings.ToLower(strings.TrimSpace(dto.FileMD5))
	if !validMD5(md5Value) {
		return UploadInitVO{}, appErrors.New(appErrors.UploadHashInvalid)
	}
	contentType := normalizeContentType(dto.ContentType)

	if dedup, err := s.findDedup(ctx, md5Value, dto.FileSize, session); err != nil {
		return UploadInitVO{}, err
	} else if dedup != nil {
		attachment := model.AssetAttachment{
			BizType: bizType, BizID: int64(dto.BizID), FileName: fileName, FileKey: dedup.FileKey,
			FileSize: dedup.FileSize, ContentType: dedup.ContentType, FileMD5: &md5Value, Sort: 0,
			StorageProvider: dedup.StorageProvider, Bucket: dedup.Bucket,
		}
		if attachment.ContentType == nil {
			attachment.ContentType = &contentType
		}
		if err := s.db.WithContext(ctx).Create(&attachment).Error; err != nil {
			return UploadInitVO{}, err
		}
		attachmentID := api.ID(attachment.ID)
		return UploadInitVO{SessionID: nil, Instant: true, AttachmentID: &attachmentID,
			PartSize: 0, TotalParts: 0, UploadedParts: []int{}, FileName: fileName}, nil
	}

	var existing []model.AssetUploadSession
	if err := s.db.WithContext(ctx).Where(
		"create_by = ? AND biz_type = ? AND biz_id = ? AND file_md5 = ? AND file_size = ? AND status = ?",
		session.UserID, bizType, int64(dto.BizID), md5Value, dto.FileSize, sessionUploading).
		Order("id DESC").Limit(1).Find(&existing).Error; err != nil {
		return UploadInitVO{}, err
	}
	if len(existing) > 0 {
		if existing[0].ExpireTime.Before(time.Now()) {
			s.abortInternal(ctx, existing[0])
		} else {
			return s.buildInit(ctx, existing[0])
		}
	}

	partSize := s.storage.PartSize()
	if partSize < minPartSize {
		return UploadInitVO{}, appErrors.New(appErrors.StorageMultipartUnsupported)
	}
	total := (dto.FileSize + partSize - 1) / partSize
	if total > maxParts {
		return UploadInitVO{}, appErrors.New(appErrors.UploadTooManyParts)
	}
	port, err := s.storage.ForWrite()
	if err != nil {
		return UploadInitVO{}, err
	}
	token := randomID()
	finalKey := buildObjectKey(tenantID(session), bizType, int64(dto.BizID), extension)
	partPrefix := buildPartPrefix(tenantID(session), bizType, int64(dto.BizID), token)
	uploadSession := model.AssetUploadSession{
		BizType: bizType, BizID: int64(dto.BizID), FileName: fileName, FileSize: dto.FileSize,
		ContentType: &contentType, FileMD5: md5Value, StorageProvider: port.Provider(),
		Bucket: strPtr(port.Bucket()), PartSize: partSize, TotalParts: int(total),
		PartPrefix: partPrefix, FinalFileKey: finalKey, Status: sessionUploading,
		ExpireTime: time.Now().Add(s.storage.SessionTTL()),
	}
	if err := s.db.WithContext(ctx).Create(&uploadSession).Error; err != nil {
		return UploadInitVO{}, err
	}
	return s.buildInit(ctx, uploadSession)
}

func (s *UploadService) Status(ctx context.Context, sessionID int64, session *cauth.Session) (UploadStatusVO, error) {
	uploadSession, err := s.requireSession(ctx, sessionID, session)
	if err != nil {
		return UploadStatusVO{}, err
	}
	if uploadSession.Status == sessionUploading && uploadSession.ExpireTime.Before(time.Now()) {
		s.abortInternal(ctx, uploadSession)
	}
	parts, err := s.uploadedParts(ctx, uploadSession.ID)
	if err != nil {
		return UploadStatusVO{}, err
	}
	return UploadStatusVO{
		SessionID: apiID(uploadSession.ID), Status: uploadSession.Status,
		AttachmentID: apiIDPtr(uploadSession.AttachmentID), FileSize: uploadSession.FileSize,
		PartSize: uploadSession.PartSize, TotalParts: uploadSession.TotalParts,
		UploadedParts: parts, FileName: uploadSession.FileName,
	}, nil
}

func (s *UploadService) UploadPart(ctx context.Context, sessionID int64, partNumber int, file multipart.File,
	header *multipart.FileHeader, session *cauth.Session) error {
	uploadSession, err := s.requireSession(ctx, sessionID, session)
	if err != nil {
		return err
	}
	if _, err := s.items.Detail(ctx, uploadSession.BizID, session); err != nil {
		return err
	}
	if err := assertUploading(uploadSession); err != nil {
		return err
	}
	if partNumber < 1 || partNumber > uploadSession.TotalParts {
		return appErrors.New(appErrors.UploadPartInvalid)
	}
	expected := expectedPartSize(uploadSession, partNumber)
	if file == nil || header == nil || header.Size != expected {
		return appErrors.New(appErrors.UploadPartInvalid)
	}
	port, err := s.storage.ForProvider(uploadSession.StorageProvider)
	if err != nil {
		return err
	}
	partKey := uploadSession.PartPrefix + "/" + itoaInt(partNumber)
	if err := port.Put(ctx, partKey, file, expected, "application/octet-stream"); err != nil {
		return err
	}
	var existing []model.AssetUploadPart
	if err := s.db.WithContext(ctx).Where("session_id = ? AND part_number = ?", sessionID, partNumber).
		Limit(1).Find(&existing).Error; err != nil {
		return err
	}
	if len(existing) == 0 {
		part := model.AssetUploadPart{SessionID: sessionID, PartNumber: partNumber, PartSize: expected}
		return s.db.WithContext(ctx).Create(&part).Error
	}
	return s.db.WithContext(ctx).Model(&model.AssetUploadPart{}).Where("id = ?", existing[0].ID).
		Update("part_size", expected).Error
}

func (s *UploadService) Complete(ctx context.Context, sessionID int64, session *cauth.Session) (int64, error) {
	uploadSession, err := s.requireSession(ctx, sessionID, session)
	if err != nil {
		return 0, err
	}
	if _, err := s.items.Detail(ctx, uploadSession.BizID, session); err != nil {
		return 0, err
	}
	if uploadSession.Status == sessionCompleted {
		if uploadSession.AttachmentID != nil {
			return *uploadSession.AttachmentID, nil
		}
		return 0, appErrors.New(appErrors.UploadIncomplete)
	}
	if err := assertUploading(uploadSession); err != nil {
		return 0, err
	}
	var parts []model.AssetUploadPart
	if err := s.db.WithContext(ctx).Where("session_id = ?", sessionID).
		Order("part_number ASC").Find(&parts).Error; err != nil {
		return 0, err
	}
	sourceKeys, err := verifyParts(uploadSession, parts)
	if err != nil {
		return 0, err
	}
	port, err := s.storage.ForProvider(uploadSession.StorageProvider)
	if err != nil {
		return 0, err
	}
	contentType := "application/octet-stream"
	if uploadSession.ContentType != nil && *uploadSession.ContentType != "" {
		contentType = *uploadSession.ContentType
	}
	if err := port.Compose(ctx, uploadSession.FinalFileKey, sourceKeys, contentType); err != nil {
		return 0, err
	}
	attachment := model.AssetAttachment{
		BizType: uploadSession.BizType, BizID: uploadSession.BizID, FileName: uploadSession.FileName,
		FileKey: uploadSession.FinalFileKey, FileSize: uploadSession.FileSize,
		ContentType: uploadSession.ContentType, FileMD5: &uploadSession.FileMD5, Sort: 0,
		StorageProvider: uploadSession.StorageProvider, Bucket: uploadSession.Bucket,
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&attachment).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.AssetUploadSession{}).Where("id = ?", sessionID).
			Updates(map[string]any{"status": sessionCompleted, "attachment_id": attachment.ID}).Error; err != nil {
			return err
		}
		return tx.Where("session_id = ?", sessionID).Delete(&model.AssetUploadPart{}).Error
	})
	if err != nil {
		safeDelete(ctx, port, uploadSession.FinalFileKey)
		return 0, err
	}
	for _, part := range parts {
		if err := port.Delete(ctx, uploadSession.PartPrefix+"/"+itoaInt(part.PartNumber)); err != nil {
			slog.Warn("清理分片对象失败", "key", uploadSession.PartPrefix, "part", part.PartNumber)
		}
	}
	return attachment.ID, nil
}

func (s *UploadService) Abort(ctx context.Context, sessionID int64, session *cauth.Session) error {
	uploadSession, err := s.requireSession(ctx, sessionID, session)
	if err != nil {
		return err
	}
	if _, err := s.items.Detail(ctx, uploadSession.BizID, session); err != nil {
		return err
	}
	if uploadSession.Status == sessionCompleted {
		return nil
	}
	s.abortInternal(ctx, uploadSession)
	return nil
}

func (s *UploadService) buildInit(ctx context.Context, uploadSession model.AssetUploadSession) (UploadInitVO, error) {
	parts, err := s.uploadedParts(ctx, uploadSession.ID)
	if err != nil {
		return UploadInitVO{}, err
	}
	sessionID := api.ID(uploadSession.ID)
	return UploadInitVO{
		SessionID: &sessionID, Instant: false, AttachmentID: nil,
		PartSize: uploadSession.PartSize, TotalParts: uploadSession.TotalParts,
		UploadedParts: parts, FileName: uploadSession.FileName,
	}, nil
}

func (s *UploadService) uploadedParts(ctx context.Context, sessionID int64) ([]int, error) {
	var parts []model.AssetUploadPart
	if err := s.db.WithContext(ctx).Where("session_id = ?", sessionID).
		Order("part_number ASC").Find(&parts).Error; err != nil {
		return nil, err
	}
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		out = append(out, part.PartNumber)
	}
	sort.Ints(out)
	return out, nil
}

func (s *UploadService) requireSession(ctx context.Context, sessionID int64, session *cauth.Session) (model.AssetUploadSession, error) {
	var rows []model.AssetUploadSession
	if err := s.db.WithContext(ctx).Where("id = ? AND create_by = ?", sessionID, session.UserID).
		Limit(1).Find(&rows).Error; err != nil {
		return model.AssetUploadSession{}, err
	}
	if len(rows) == 0 {
		return model.AssetUploadSession{}, appErrors.New(appErrors.UploadSessionNotFound)
	}
	return rows[0], nil
}

func (s *UploadService) findDedup(ctx context.Context, md5Value string, fileSize int64,
	session *cauth.Session) (*model.AssetAttachment, error) {
	var rows []model.AssetAttachment
	if err := s.db.WithContext(ctx).Where("biz_type = ? AND file_md5 = ? AND file_size = ?",
		BizAssetItem, md5Value, fileSize).Order("id ASC").Limit(1).Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	if _, err := s.items.Detail(ctx, rows[0].BizID, session); err != nil {
		if _, ok := err.(*appErrors.BizError); ok {
			return nil, nil
		}
		return nil, err
	}
	return &rows[0], nil
}

func (s *UploadService) abortInternal(ctx context.Context, uploadSession model.AssetUploadSession) {
	if port, err := s.storage.ForProvider(uploadSession.StorageProvider); err == nil {
		s.cleanupParts(ctx, uploadSession, port)
	}
	_ = s.db.WithContext(ctx).Model(&model.AssetUploadSession{}).Where("id = ?", uploadSession.ID).
		Update("status", sessionAborted).Error
}

func (s *UploadService) cleanupParts(ctx context.Context, uploadSession model.AssetUploadSession, port storage.Port) {
	var parts []model.AssetUploadPart
	if err := s.db.WithContext(ctx).Where("session_id = ?", uploadSession.ID).Find(&parts).Error; err != nil {
		return
	}
	for _, part := range parts {
		if err := port.Delete(ctx, uploadSession.PartPrefix+"/"+itoaInt(part.PartNumber)); err != nil {
			slog.Warn("清理分片对象失败", "key", uploadSession.PartPrefix, "part", part.PartNumber)
		}
	}
	_ = s.db.WithContext(ctx).Where("session_id = ?", uploadSession.ID).
		Delete(&model.AssetUploadPart{}).Error
}

func assertUploading(uploadSession model.AssetUploadSession) error {
	if uploadSession.Status == sessionCompleted || uploadSession.Status == sessionAborted {
		return appErrors.New(appErrors.UploadSessionNotFound)
	}
	if uploadSession.ExpireTime.Before(time.Now()) {
		return appErrors.New(appErrors.UploadSessionExpired)
	}
	return nil
}

func verifyParts(uploadSession model.AssetUploadSession, parts []model.AssetUploadPart) ([]string, error) {
	if len(parts) != uploadSession.TotalParts {
		return nil, appErrors.New(appErrors.UploadIncomplete)
	}
	keys := make([]string, 0, uploadSession.TotalParts)
	var totalSize int64
	for index, part := range parts {
		expectedNumber := index + 1
		expectedSize := expectedPartSize(uploadSession, expectedNumber)
		if part.PartNumber != expectedNumber || part.PartSize != expectedSize {
			return nil, appErrors.New(appErrors.UploadIncomplete)
		}
		keys = append(keys, uploadSession.PartPrefix+"/"+itoaInt(expectedNumber))
		totalSize += expectedSize
	}
	if totalSize != uploadSession.FileSize {
		return nil, appErrors.New(appErrors.UploadIncomplete)
	}
	return keys, nil
}

func expectedPartSize(uploadSession model.AssetUploadSession, partNumber int) int64 {
	start := int64(partNumber-1) * uploadSession.PartSize
	remaining := uploadSession.FileSize - start
	if remaining < uploadSession.PartSize {
		return remaining
	}
	return uploadSession.PartSize
}

func normalizeContentType(contentType string) string {
	if strings.TrimSpace(contentType) == "" {
		return "application/octet-stream"
	}
	return strings.TrimSpace(contentType)
}

func validMD5(value string) bool {
	if len(value) != 32 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func itoaInt(v int) string { return itoa64(int64(v)) }
