package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent/auditlog"
	projectmodel "github.com/projectsphere/backend/ent/project"
	taskmodel "github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/taskattachment"
)

func TestTaskAttachmentUploadDownloadDeleteAndTenantIsolation(t *testing.T) {
	// Use a temporary directory for physical attachment storage.
	t.Setenv(
		"ATTACHMENT_STORAGE_PATH",
		filepath.Join(t.TempDir(), "task-attachments"),
	)

	env := newSecurityTestEnv(t)
	ctx := context.Background()

	// Create a project and task belonging to Tenant A.
	projectA, err := env.client.Project.Create().
		SetTenantID(env.tenantA.ID).
		SetManagerID(env.managerA.ID).
		SetName("Attachment Integration Project").
		SetStatus(projectmodel.Status("ACTIVE")).
		SetPriority(projectmodel.Priority("MEDIUM")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Tenant A project: %v", err)
	}

	taskA, err := env.client.Task.Create().
		SetTenantID(env.tenantA.ID).
		SetProjectID(projectA.ID).
		SetCreatedByID(env.adminA.ID).
		SetTitle("Attachment Integration Task").
		SetStatus(taskmodel.Status("TODO")).
		SetPriority(taskmodel.Priority("LOW")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Tenant A task: %v", err)
	}

	adminAToken := tokenForUser(
		t,
		env.adminA,
		env.tenantA.ID.String(),
	)

	adminBToken := tokenForUser(
		t,
		env.adminB,
		env.tenantB.ID.String(),
	)

	taskAPath := "/api/v1/tasks/" + taskA.ID.String()
	taskBPath := "/api/v1/tasks/" + env.taskB.ID.String()

	fileName := "attachment-test.txt"
	fileContent := []byte("ProjectSphere attachment integration test.")

	// 1. Upload a file for Tenant A.
	uploadResponse := performAttachmentUpload(
		t,
		env.router,
		taskAPath+"/attachments",
		adminAToken,
		fileName,
		fileContent,
	)

	if uploadResponse.Code != http.StatusCreated {
		t.Fatalf(
			"upload Tenant A attachment: expected 201, got %d: %s",
			uploadResponse.Code,
			uploadResponse.Body.String(),
		)
	}

	var uploadResult struct {
		Attachment struct {
			ID        string `json:"id"`
			FileName  string `json:"file_name"`
			SizeBytes int64  `json:"size_bytes"`
		} `json:"attachment"`
	}

	if err := json.Unmarshal(
		uploadResponse.Body.Bytes(),
		&uploadResult,
	); err != nil {
		t.Fatalf("decode attachment upload response: %v", err)
	}

	attachmentAID, err := uuid.Parse(uploadResult.Attachment.ID)
	if err != nil || attachmentAID == uuid.Nil {
		t.Fatalf(
			"invalid attachment ID returned: %q",
			uploadResult.Attachment.ID,
		)
	}

	if uploadResult.Attachment.FileName != fileName {
		t.Fatalf(
			"expected filename %q, got %q",
			fileName,
			uploadResult.Attachment.FileName,
		)
	}

	if uploadResult.Attachment.SizeBytes != int64(len(fileContent)) {
		t.Fatalf(
			"expected size %d, got %d",
			len(fileContent),
			uploadResult.Attachment.SizeBytes,
		)
	}

	// 2. Verify attachment metadata and physical file.
	attachmentA, err := env.client.TaskAttachment.Query().
		Where(taskattachment.ID(attachmentAID)).
		Only(ctx)
	if err != nil {
		t.Fatalf("retrieve uploaded attachment metadata: %v", err)
	}

	if attachmentA.TenantID != env.tenantA.ID {
		t.Fatal("attachment has an unexpected tenant ID")
	}

	if attachmentA.TaskID != taskA.ID {
		t.Fatal("attachment has an unexpected task ID")
	}

	if attachmentA.UploadedByID != env.adminA.ID {
		t.Fatal("attachment has an unexpected uploader")
	}

	storedContent, err := os.ReadFile(attachmentA.StoragePath)
	if err != nil {
		t.Fatalf("read stored physical attachment: %v", err)
	}

	if string(storedContent) != string(fileContent) {
		t.Fatal("stored attachment content does not match uploaded content")
	}

	// 3. List attachments through the authenticated API.
	listResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		taskAPath+"/attachments",
		adminAToken,
		"",
		nil,
	)

	if listResponse.Code != http.StatusOK {
		t.Fatalf(
			"list attachments: expected 200, got %d: %s",
			listResponse.Code,
			listResponse.Body.String(),
		)
	}

	var listResult struct {
		Attachments []struct {
			ID       string `json:"id"`
			FileName string `json:"file_name"`
		} `json:"attachments"`
	}

	if err := json.Unmarshal(
		listResponse.Body.Bytes(),
		&listResult,
	); err != nil {
		t.Fatalf("decode attachment list: %v", err)
	}

	if len(listResult.Attachments) != 1 {
		t.Fatalf(
			"expected one attachment, got %d",
			len(listResult.Attachments),
		)
	}

	if listResult.Attachments[0].ID != attachmentAID.String() {
		t.Fatal("attachment listing returned an unexpected ID")
	}

	// 4. Download the attachment and verify its content.
	downloadPath := taskAPath +
		"/attachments/" +
		attachmentAID.String() +
		"/download"

	downloadResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		downloadPath,
		adminAToken,
		"",
		nil,
	)

	if downloadResponse.Code != http.StatusOK {
		t.Fatalf(
			"download attachment: expected 200, got %d: %s",
			downloadResponse.Code,
			downloadResponse.Body.String(),
		)
	}

	if string(downloadResponse.Body.Bytes()) != string(fileContent) {
		t.Fatal("downloaded attachment content does not match original file")
	}

	// 5. Upload a separate attachment for Tenant B.
	fileContentB := []byte("Tenant B private attachment.")

	uploadBResponse := performAttachmentUpload(
		t,
		env.router,
		taskBPath+"/attachments",
		adminBToken,
		"tenant-b-file.txt",
		fileContentB,
	)

	if uploadBResponse.Code != http.StatusCreated {
		t.Fatalf(
			"upload Tenant B attachment: expected 201, got %d: %s",
			uploadBResponse.Code,
			uploadBResponse.Body.String(),
		)
	}

	var uploadBResult struct {
		Attachment struct {
			ID string `json:"id"`
		} `json:"attachment"`
	}

	if err := json.Unmarshal(
		uploadBResponse.Body.Bytes(),
		&uploadBResult,
	); err != nil {
		t.Fatalf("decode Tenant B upload response: %v", err)
	}

	attachmentBID, err := uuid.Parse(uploadBResult.Attachment.ID)
	if err != nil || attachmentBID == uuid.Nil {
		t.Fatalf(
			"invalid Tenant B attachment ID: %q",
			uploadBResult.Attachment.ID,
		)
	}

	// 6. Tenant A must not list Tenant B's task attachments.
	foreignListResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		taskBPath+"/attachments",
		adminAToken,
		"",
		nil,
	)

	if foreignListResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant attachment listing: expected 404, got %d: %s",
			foreignListResponse.Code,
			foreignListResponse.Body.String(),
		)
	}

	// Tenant A must not download Tenant B's attachment.
	foreignDownloadPath := taskBPath +
		"/attachments/" +
		attachmentBID.String() +
		"/download"

	foreignDownloadResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		foreignDownloadPath,
		adminAToken,
		"",
		nil,
	)

	if foreignDownloadResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant attachment download: expected 404, got %d: %s",
			foreignDownloadResponse.Code,
			foreignDownloadResponse.Body.String(),
		)
	}

	// Tenant A must not delete Tenant B's attachment.
	foreignDeletePath := taskBPath +
		"/attachments/" +
		attachmentBID.String()

	foreignDeleteResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodDelete,
		foreignDeletePath,
		adminAToken,
		"",
		nil,
	)

	if foreignDeleteResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant attachment deletion: expected 404, got %d: %s",
			foreignDeleteResponse.Code,
			foreignDeleteResponse.Body.String(),
		)
	}

	// Verify Tenant B's attachment still exists.
	if exists, err := env.client.TaskAttachment.Query().
		Where(taskattachment.ID(attachmentBID)).
		Exist(ctx); err != nil {
		t.Fatalf("verify Tenant B attachment: %v", err)
	} else if !exists {
		t.Fatal("Tenant B attachment was deleted by Tenant A")
	}

	// Verify Tenant B can still download its own attachment.
	ownDownloadResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		foreignDownloadPath,
		adminBToken,
		"",
		nil,
	)

	if ownDownloadResponse.Code != http.StatusOK {
		t.Fatalf(
			"Tenant B attachment download: expected 200, got %d: %s",
			ownDownloadResponse.Code,
			ownDownloadResponse.Body.String(),
		)
	}

	if string(ownDownloadResponse.Body.Bytes()) != string(fileContentB) {
		t.Fatal("Tenant B attachment content was unexpectedly changed")
	}

	// 7. Delete Tenant A's own attachment.
	deleteResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodDelete,
		taskAPath+"/attachments/"+attachmentAID.String(),
		adminAToken,
		"",
		nil,
	)

	if deleteResponse.Code != http.StatusOK {
		t.Fatalf(
			"delete attachment: expected 200, got %d: %s",
			deleteResponse.Code,
			deleteResponse.Body.String(),
		)
	}

	// Verify database metadata was removed.
	if exists, err := env.client.TaskAttachment.Query().
		Where(taskattachment.ID(attachmentAID)).
		Exist(ctx); err != nil {
		t.Fatalf("verify attachment metadata deletion: %v", err)
	} else if exists {
		t.Fatal("attachment metadata still exists after deletion")
	}

	// Verify the physical file was removed.
	if _, err := os.Stat(attachmentA.StoragePath); !errors.Is(err, os.ErrNotExist) {
		if err != nil {
			t.Fatalf("check deleted attachment file: %v", err)
		}
		t.Fatal("physical attachment file still exists after deletion")
	}

	// 8. Verify upload audit log.
	uploadAudits, err := env.client.AuditLog.Query().
		Where(
			auditlog.TenantIDEQ(env.tenantA.ID),
			auditlog.ActorIDEQ(env.adminA.ID),
			auditlog.ActionEQ("task_attachment_created"),
			auditlog.EntityTypeEQ("task_attachment"),
			auditlog.EntityID(attachmentAID.String()),
		).
		All(ctx)
	if err != nil {
		t.Fatalf("query attachment upload audit: %v", err)
	}

	if len(uploadAudits) != 1 {
		t.Fatalf(
			"expected one upload audit record, got %d",
			len(uploadAudits),
		)
	}

	// 9. Verify deletion audit log.
	deleteAudits, err := env.client.AuditLog.Query().
		Where(
			auditlog.TenantIDEQ(env.tenantA.ID),
			auditlog.ActorIDEQ(env.adminA.ID),
			auditlog.ActionEQ("task_attachment_deleted"),
			auditlog.EntityTypeEQ("task_attachment"),
			auditlog.EntityID(attachmentAID.String()),
		).
		All(ctx)
	if err != nil {
		t.Fatalf("query attachment deletion audit: %v", err)
	}

	if len(deleteAudits) != 1 {
		t.Fatalf(
			"expected one deletion audit record, got %d",
			len(deleteAudits),
		)
	}

	t.Log("Task Attachment integration checks passed:")
	t.Log("1. Attachment uploaded through authenticated HTTP API")
	t.Log("2. Attachment metadata persisted in PostgreSQL")
	t.Log("3. Physical file stored with correct contents")
	t.Log("4. Attachment listing verified")
	t.Log("5. Download returned the original file contents")
	t.Log("6. Cross-tenant listing rejected")
	t.Log("7. Cross-tenant download rejected")
	t.Log("8. Cross-tenant deletion rejected")
	t.Log("9. Tenant B attachment remained unchanged")
	t.Log("10. Attachment metadata and physical file deleted")
	t.Log("11. Upload audit record created")
	t.Log("12. Deletion audit record created")
}

func performAttachmentUpload(
	t *testing.T,
	router http.Handler,
	path string,
	token string,
	fileName string,
	content []byte,
) *httptest.ResponseRecorder {
	t.Helper()

	var bodyBuffer = new(bytes.Buffer)

	writer := multipart.NewWriter(bodyBuffer)

	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatalf("create multipart file field: %v", err)
	}

	if _, err := part.Write(content); err != nil {
		t.Fatalf("write multipart file content: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPost,
		path,
		bodyBuffer,
	)

	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", writer.FormDataContentType())

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}
