package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent/auditlog"
	projectmodel "github.com/projectsphere/backend/ent/project"
	taskmodel "github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/taskcomment"
)

func TestTaskCommentCreateListTenantIsolationAndAudit(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	// Create a project and task in Tenant A.
	projectA, err := env.client.Project.Create().
		SetTenantID(env.tenantA.ID).
		SetManagerID(env.managerA.ID).
		SetName("Comment Integration Project").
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
		SetTitle("Comment Integration Task").
		SetStatus(taskmodel.Status("TODO")).
		SetPriority(taskmodel.Priority("LOW")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Tenant A task: %v", err)
	}

	adminToken := tokenForUser(
		t,
		env.adminA,
		env.tenantA.ID.String(),
	)

	commentPath := "/api/v1/tasks/" + taskA.ID.String() + "/comments"

	// 1. Create a comment through the authenticated HTTP API.
	commentBody := "Integration comment from Tenant A admin"

	createResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		commentPath,
		adminToken,
		"",
		map[string]any{
			"body": commentBody,
		},
	)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf(
			"create comment: expected 201, got %d: %s",
			createResponse.Code,
			createResponse.Body.String(),
		)
	}

	var createResult struct {
		Comment struct {
			ID       string `json:"id"`
			Body     string `json:"body"`
			AuthorID string `json:"author_id"`
			TaskID   string `json:"task_id"`
		} `json:"comment"`
	}

	if err := json.Unmarshal(createResponse.Body.Bytes(), &createResult); err != nil {
		t.Fatalf("decode created comment: %v", err)
	}

	commentID, err := uuid.Parse(createResult.Comment.ID)
	if err != nil || commentID == uuid.Nil {
		t.Fatalf(
			"response contains invalid comment ID: %q",
			createResult.Comment.ID,
		)
	}

	if createResult.Comment.Body != commentBody {
		t.Fatalf(
			"expected comment body %q, got %q",
			commentBody,
			createResult.Comment.Body,
		)
	}

	if createResult.Comment.AuthorID != env.adminA.ID.String() {
		t.Fatalf(
			"expected authenticated author %s, got %s",
			env.adminA.ID,
			createResult.Comment.AuthorID,
		)
	}

	if createResult.Comment.TaskID != taskA.ID.String() {
		t.Fatalf(
			"expected task ID %s, got %s",
			taskA.ID,
			createResult.Comment.TaskID,
		)
	}

	// 2. Retrieve comments through the HTTP API.
	listResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		commentPath,
		adminToken,
		"",
		nil,
	)

	if listResponse.Code != http.StatusOK {
		t.Fatalf(
			"list comments: expected 200, got %d: %s",
			listResponse.Code,
			listResponse.Body.String(),
		)
	}

	var listResult struct {
		Comments []struct {
			ID       string `json:"id"`
			Body     string `json:"body"`
			AuthorID string `json:"author_id"`
		} `json:"comments"`
	}

	if err := json.Unmarshal(listResponse.Body.Bytes(), &listResult); err != nil {
		t.Fatalf("decode comment list: %v", err)
	}

	if len(listResult.Comments) != 1 {
		t.Fatalf(
			"expected 1 comment, got %d",
			len(listResult.Comments),
		)
	}

	if listResult.Comments[0].ID != commentID.String() {
		t.Fatal("comment list returned an unexpected comment ID")
	}

	if listResult.Comments[0].Body != commentBody {
		t.Fatal("comment list returned an unexpected comment body")
	}

	// 3. Tenant A cannot retrieve comments belonging to Tenant B's task.
	foreignCommentPath := "/api/v1/tasks/" +
		env.taskB.ID.String() +
		"/comments"

	foreignListResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		foreignCommentPath,
		adminToken,
		"",
		nil,
	)

	if foreignListResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant comment listing: expected 404, got %d: %s",
			foreignListResponse.Code,
			foreignListResponse.Body.String(),
		)
	}

	// 4. Tenant A cannot create comments on Tenant B's task.
	foreignCreateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		foreignCommentPath,
		adminToken,
		"",
		map[string]any{
			"body": "Unauthorized cross-tenant comment",
		},
	)

	if foreignCreateResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant comment creation: expected 404, got %d: %s",
			foreignCreateResponse.Code,
			foreignCreateResponse.Body.String(),
		)
	}

	// 5. Verify comment persistence in PostgreSQL.
	persistedComments, err := env.client.TaskComment.Query().
		Where(
			taskcomment.TenantIDEQ(env.tenantA.ID),
			taskcomment.TaskIDEQ(taskA.ID),
		).
		All(ctx)
	if err != nil {
		t.Fatalf("query persisted comments: %v", err)
	}

	if len(persistedComments) != 1 {
		t.Fatalf(
			"expected 1 persisted comment, got %d",
			len(persistedComments),
		)
	}

	if persistedComments[0].AuthorID != env.adminA.ID {
		t.Fatal("persisted comment has an unexpected author")
	}

	foreignComments, err := env.client.TaskComment.Query().
		Where(taskcomment.TenantIDEQ(env.tenantB.ID)).
		All(ctx)
	if err != nil {
		t.Fatalf("query Tenant B comments: %v", err)
	}

	if len(foreignComments) != 0 {
		t.Fatalf(
			"expected no Tenant B comments, got %d",
			len(foreignComments),
		)
	}

	// 6. Verify comment creation generated an audit record.
	auditEntries, err := env.client.AuditLog.Query().
		Where(
			auditlog.TenantIDEQ(env.tenantA.ID),
			auditlog.ActorIDEQ(env.adminA.ID),
			auditlog.ActionEQ("task_comment_created"),
			auditlog.EntityTypeEQ("task_comment"),
		).
		All(ctx)
	if err != nil {
		t.Fatalf("query comment audit records: %v", err)
	}

	if len(auditEntries) != 1 {
		t.Fatalf(
			"expected 1 comment audit record, got %d",
			len(auditEntries),
		)
	}

	if auditEntries[0].EntityID != commentID.String() {
		t.Fatalf(
			"expected audit entity ID %s, got %s",
			commentID,
			auditEntries[0].EntityID,
		)
	}

	t.Log("Task Comment integration checks passed:")
	t.Log("1. Comment created through authenticated HTTP API")
	t.Log("2. Authenticated author identity recorded correctly")
	t.Log("3. Comments retrieved through HTTP API")
	t.Log("4. Comment persisted in PostgreSQL")
	t.Log("5. Cross-tenant comment listing rejected")
	t.Log("6. Cross-tenant comment creation rejected")
	t.Log("7. Comment audit record created successfully")
}

func TestTaskCommentRejectsBlankBodyAndInvalidTask(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	// Create a task belonging to Tenant A.
	projectA, err := env.client.Project.Create().
		SetTenantID(env.tenantA.ID).
		SetManagerID(env.managerA.ID).
		SetName("Blank Comment Test Project").
		SetStatus(projectmodel.Status("ACTIVE")).
		SetPriority(projectmodel.Priority("MEDIUM")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	taskA, err := env.client.Task.Create().
		SetTenantID(env.tenantA.ID).
		SetProjectID(projectA.ID).
		SetCreatedByID(env.adminA.ID).
		SetTitle("Blank Comment Test Task").
		SetStatus(taskmodel.Status("TODO")).
		SetPriority(taskmodel.Priority("LOW")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	adminToken := tokenForUser(
		t,
		env.adminA,
		env.tenantA.ID.String(),
	)

	commentPath := "/api/v1/tasks/" + taskA.ID.String() + "/comments"

	// Whitespace-only comments must be rejected.
	blankResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		commentPath,
		adminToken,
		"",
		map[string]any{
			"body": "   ",
		},
	)

	if blankResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"blank comment: expected 400, got %d: %s",
			blankResponse.Code,
			blankResponse.Body.String(),
		)
	}

	// Invalid task UUIDs must be rejected.
	invalidTaskResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/tasks/not-a-valid-uuid/comments",
		adminToken,
		"",
		nil,
	)

	if invalidTaskResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"invalid task ID: expected 400, got %d: %s",
			invalidTaskResponse.Code,
			invalidTaskResponse.Body.String(),
		)
	}
}
