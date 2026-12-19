package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

const (
	maxTaskAttachmentSize int64 = 10 * 1024 * 1024
)

var (
	ErrTaskAttachmentInvalidFile = errors.New(
		"invalid attachment file",
	)

	ErrTaskAttachmentTooLarge = errors.New(
		"attachment exceeds the maximum file size of 10 MB",
	)

	ErrTaskAttachmentUnsupportedType = errors.New(
		"unsupported attachment file type",
	)

	ErrTaskAttachmentFileNotFound = errors.New(
		"attachment file not found in storage",
	)
)

// TaskAttachmentService handles attachment business logic
// and physical file storage.
type TaskAttachmentService struct {
	repository  *repository.TaskAttachmentRepository
	storageRoot string
}

// TaskAttachmentUploadParams contains the uploaded file
// and authenticated user information.
type TaskAttachmentUploadParams struct {
	TenantID   uuid.UUID
	TaskID     uuid.UUID
	UploaderID uuid.UUID
	FileName   string
	File       io.Reader
}

// NewTaskAttachmentService creates a new attachment service.
func NewTaskAttachmentService(
	attachmentRepository *repository.TaskAttachmentRepository,
) *TaskAttachmentService {

	storageRoot := strings.TrimSpace(
		os.Getenv("ATTACHMENT_STORAGE_PATH"),
	)

	if storageRoot == "" {
		storageRoot = filepath.Join(
			"storage",
			"task-attachments",
		)
	}

	absoluteRoot, err := filepath.Abs(storageRoot)
	if err == nil {
		storageRoot = absoluteRoot
	}

	return &TaskAttachmentService{
		repository:  attachmentRepository,
		storageRoot: filepath.Clean(storageRoot),
	}
}

// List retrieves attachments belonging to a task
// within the authenticated tenant.
func (s *TaskAttachmentService) List(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*ent.TaskAttachment, error) {

	if s.repository == nil {
		return nil, fmt.Errorf(
			"task attachment repository is not configured",
		)
	}

	if tenantID == uuid.Nil || taskID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and task IDs are required",
		)
	}

	attachments, err := s.repository.List(
		ctx,
		tenantID,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"listing task attachments: %w",
			err,
		)
	}

	return attachments, nil
}

// Upload stores the physical file and then registers its metadata.
// If database registration fails, the stored file is removed.
func (s *TaskAttachmentService) Upload(
	ctx context.Context,
	params TaskAttachmentUploadParams,
) (*ent.TaskAttachment, error) {

	if s.repository == nil {
		return nil, fmt.Errorf(
			"task attachment repository is not configured",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.TaskID == uuid.Nil ||
		params.UploaderID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, task and uploader IDs are required",
		)
	}

	if params.File == nil {
		return nil, ErrTaskAttachmentInvalidFile
	}

	fileName, extension, err := validateAttachmentFileName(
		params.FileName,
	)
	if err != nil {
		return nil, err
	}

	tenantDirectory := filepath.Join(
		s.storageRoot,
		params.TenantID.String(),
	)

	if err := os.MkdirAll(tenantDirectory, 0700); err != nil {
		return nil, fmt.Errorf(
			"creating tenant attachment directory: %w",
			err,
		)
	}

	// Create a temporary file inside the tenant directory.
	tempFile, err := os.CreateTemp(
		tenantDirectory,
		".upload-*",
	)
	if err != nil {
		return nil, fmt.Errorf(
			"creating temporary attachment file: %w",
			err,
		)
	}

	tempPath := tempFile.Name()

	defer func() {
		_ = os.Remove(tempPath)
	}()

	// Copy at most 10 MB plus one byte.
	written, err := io.Copy(
		tempFile,
		io.LimitReader(
			params.File,
			maxTaskAttachmentSize+1,
		),
	)
	if err != nil {
		_ = tempFile.Close()

		return nil, fmt.Errorf(
			"writing uploaded attachment: %w",
			err,
		)
	}

	if written == 0 {
		_ = tempFile.Close()
		return nil, ErrTaskAttachmentInvalidFile
	}

	if written > maxTaskAttachmentSize {
		_ = tempFile.Close()
		return nil, ErrTaskAttachmentTooLarge
	}

	// Identify the actual file type using its contents.
	if _, err := tempFile.Seek(0, io.SeekStart); err != nil {
		_ = tempFile.Close()

		return nil, fmt.Errorf(
			"reading uploaded attachment: %w",
			err,
		)
	}

	header := make([]byte, 512)
	headerSize, readErr := tempFile.Read(header)

	if readErr != nil && !errors.Is(readErr, io.EOF) {
		_ = tempFile.Close()

		return nil, fmt.Errorf(
			"detecting attachment file type: %w",
			readErr,
		)
	}

	detectedType := http.DetectContentType(
		header[:headerSize],
	)

	detectedType, _, err = mime.ParseMediaType(detectedType)
	if err != nil {
		_ = tempFile.Close()

		return nil, ErrTaskAttachmentUnsupportedType
	}

	if !isAllowedAttachmentType(extension, detectedType) {
		_ = tempFile.Close()

		return nil, ErrTaskAttachmentUnsupportedType
	}

	if err := tempFile.Sync(); err != nil {
		_ = tempFile.Close()

		return nil, fmt.Errorf(
			"syncing uploaded attachment: %w",
			err,
		)
	}

	if err := tempFile.Close(); err != nil {
		return nil, fmt.Errorf(
			"closing temporary attachment file: %w",
			err,
		)
	}

	// Generate an unpredictable storage filename.
	storedName := uuid.NewString() + extension

	finalPath := filepath.Join(
		tenantDirectory,
		storedName,
	)

	// Move the completed temporary file into its final location.
	if err := os.Rename(tempPath, finalPath); err != nil {
		return nil, fmt.Errorf(
			"storing uploaded attachment: %w",
			err,
		)
	}

	// Register attachment metadata in PostgreSQL.
	createdAttachment, err := s.repository.Create(
		ctx,
		repository.TaskAttachmentCreateParams{
			TenantID:    params.TenantID,
			TaskID:      params.TaskID,
			UploaderID:  params.UploaderID,
			FileName:    fileName,
			StoragePath: finalPath,
			MimeType:    detectedType,
			SizeBytes:   written,
		},
	)

	if err != nil {
		// Avoid leaving a physical file without database metadata.
		if removeErr := os.Remove(finalPath); removeErr != nil &&
			!errors.Is(removeErr, os.ErrNotExist) {
			return nil, fmt.Errorf(
				"registering attachment failed: %w; file cleanup failed: %v",
				err,
				removeErr,
			)
		}

		return nil, fmt.Errorf(
			"registering uploaded attachment: %w",
			err,
		)
	}

	return createdAttachment, nil
}

// Open retrieves an attachment and opens its physical file.
// Both the attachment and task must belong to the authenticated tenant.
func (s *TaskAttachmentService) Open(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
	attachmentID uuid.UUID,
) (*ent.TaskAttachment, *os.File, error) {

	if s.repository == nil {
		return nil, nil, fmt.Errorf(
			"task attachment repository is not configured",
		)
	}

	if tenantID == uuid.Nil ||
		taskID == uuid.Nil ||
		attachmentID == uuid.Nil {
		return nil, nil, fmt.Errorf(
			"valid tenant, task and attachment IDs are required",
		)
	}

	attachment, err := s.repository.GetByID(
		ctx,
		tenantID,
		attachmentID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"getting task attachment: %w",
			err,
		)
	}

	// Prevent using an attachment ID from another task.
	if attachment.TaskID != taskID {
		return nil, nil, repository.ErrTaskAttachmentNotFound
	}

	filePath, err := s.resolveStoragePath(
		tenantID,
		attachment.StoragePath,
	)
	if err != nil {
		return nil, nil, err
	}

	file, err := os.Open(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, ErrTaskAttachmentFileNotFound
		}

		return nil, nil, fmt.Errorf(
			"opening stored attachment: %w",
			err,
		)
	}

	return attachment, file, nil
}

// Delete removes an attachment's metadata and physical file.
//
// The physical file is temporarily renamed before the database
// deletion. If the database operation fails, the original file
// is restored.
func (s *TaskAttachmentService) Delete(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	taskID uuid.UUID,
	attachmentID uuid.UUID,
) error {

	if s.repository == nil {
		return fmt.Errorf(
			"task attachment repository is not configured",
		)
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		taskID == uuid.Nil ||
		attachmentID == uuid.Nil {
		return fmt.Errorf(
			"valid tenant, actor, task and attachment IDs are required",
		)
	}

	attachment, err := s.repository.GetByID(
		ctx,
		tenantID,
		attachmentID,
	)
	if err != nil {
		return fmt.Errorf(
			"getting attachment for deletion: %w",
			err,
		)
	}

	if attachment.TaskID != taskID {
		return repository.ErrTaskAttachmentNotFound
	}

	filePath, err := s.resolveStoragePath(
		tenantID,
		attachment.StoragePath,
	)
	if err != nil {
		return err
	}

	// Rename the file first so it can be restored if the
	// database deletion fails.
	quarantinePath := filePath + ".deleting-" + uuid.NewString()

	if err := os.Rename(filePath, quarantinePath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrTaskAttachmentFileNotFound
		}

		return fmt.Errorf(
			"temporarily moving attachment for deletion: %w",
			err,
		)
	}

	// Delete metadata and create the audit entry transactionally.
	_, err = s.repository.Delete(
		ctx,
		tenantID,
		actorID,
		attachmentID,
	)
	if err != nil {
		// Restore the original physical file.
		if restoreErr := os.Rename(quarantinePath, filePath); restoreErr != nil {
			return fmt.Errorf(
				"deleting attachment failed: %w; restoring file failed: %v",
				err,
				restoreErr,
			)
		}

		return fmt.Errorf(
			"deleting attachment: %w",
			err,
		)
	}

	// The database record is now deleted.
	// Remove the temporarily renamed physical file.
	if err := os.Remove(quarantinePath); err != nil {
		return fmt.Errorf(
			"attachment metadata was deleted but physical file cleanup failed: %w",
			err,
		)
	}

	return nil
}

// resolveStoragePath ensures that a stored path belongs to
// the authenticated tenant's attachment directory.
func (s *TaskAttachmentService) resolveStoragePath(
	tenantID uuid.UUID,
	storagePath string,
) (string, error) {

	if tenantID == uuid.Nil || storagePath == "" {
		return "", ErrTaskAttachmentInvalidFile
	}

	absolutePath, err := filepath.Abs(
		filepath.Clean(storagePath),
	)
	if err != nil {
		return "", fmt.Errorf(
			"resolving attachment path: %w",
			err,
		)
	}

	tenantDirectory := filepath.Join(
		s.storageRoot,
		tenantID.String(),
	)

	relativePath, err := filepath.Rel(
		tenantDirectory,
		absolutePath,
	)
	if err != nil {
		return "", ErrTaskAttachmentInvalidFile
	}

	if relativePath == "." ||
		relativePath == ".." ||
		strings.HasPrefix(
			relativePath,
			".."+string(os.PathSeparator),
		) ||
		filepath.IsAbs(relativePath) {
		return "", ErrTaskAttachmentInvalidFile
	}

	return absolutePath, nil
}

// validateAttachmentFileName checks the supplied original filename.
func validateAttachmentFileName(
	fileName string,
) (string, string, error) {

	fileName = strings.TrimSpace(
		strings.ReplaceAll(fileName, "\\", "/"),
	)

	fileName = filepath.Base(fileName)

	if fileName == "" ||
		fileName == "." ||
		fileName == "/" ||
		len(fileName) > 255 {
		return "", "", ErrTaskAttachmentInvalidFile
	}

	extension := strings.ToLower(
		filepath.Ext(fileName),
	)

	switch extension {
	case ".pdf", ".png", ".jpg", ".jpeg", ".gif", ".txt", ".csv":
		return fileName, extension, nil
	default:
		return "", "", ErrTaskAttachmentUnsupportedType
	}
}

// isAllowedAttachmentType checks the detected content type
// against the filename extension.
func isAllowedAttachmentType(
	extension string,
	detectedType string,
) bool {

	switch extension {
	case ".pdf":
		return detectedType == "application/pdf"

	case ".png":
		return detectedType == "image/png"

	case ".jpg", ".jpeg":
		return detectedType == "image/jpeg"

	case ".gif":
		return detectedType == "image/gif"

	case ".txt", ".csv":
		return detectedType == "text/plain" ||
			detectedType == "text/csv"

	default:
		return false
	}
}
