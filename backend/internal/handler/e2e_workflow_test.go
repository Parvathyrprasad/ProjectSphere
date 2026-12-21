package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"golang.org/x/crypto/bcrypt"

	projectmodel "github.com/projectsphere/backend/ent/project"
	taskmodel "github.com/projectsphere/backend/ent/task"
)

func TestEndToEndWorkflowLoginProjectTaskAssignmentAndStatus(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	// Register the real login handler on the integration test router.
	authHandler := &AuthHandler{
		Client:    env.client,
		JWTSecret: integrationSecret,
	}
	env.router.POST("/api/v1/auth/login", authHandler.Login)

	// Give the test admin a real bcrypt password.
	password := "Integration@123"
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		t.Fatalf("hash integration password: %v", err)
	}

	_, err = env.client.User.UpdateOneID(env.adminA.ID).
		SetPasswordHash(string(passwordHash)).
		Save(ctx)
	if err != nil {
		t.Fatalf("update test admin password: %v", err)
	}

	// STEP 1: Login through the real authentication handler.
	loginResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		"/api/v1/auth/login",
		"",
		"",
		map[string]any{
			"email":    env.adminA.Email,
			"password": password,
		},
	)

	if loginResponse.Code != http.StatusOK {
		t.Fatalf(
			"login: expected 200, got %d: %s",
			loginResponse.Code,
			loginResponse.Body.String(),
		)
	}

	var loginResult struct {
		Token string `json:"token"`
		User  struct {
			ID       string `json:"id"`
			Role     string `json:"role"`
			TenantID string `json:"tenant_id"`
		} `json:"user"`
	}

	if err := json.Unmarshal(loginResponse.Body.Bytes(), &loginResult); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	if loginResult.Token == "" {
		t.Fatal("login response did not contain a token")
	}

	if loginResult.User.ID != env.adminA.ID.String() {
		t.Fatal("login returned an unexpected user")
	}

	if loginResult.User.Role != "ORG_ADMIN" {
		t.Fatalf("expected ORG_ADMIN, got %q", loginResult.User.Role)
	}

	if loginResult.User.TenantID != env.tenantA.ID.String() {
		t.Fatal("login returned an unexpected tenant")
	}

	adminToken := loginResult.Token

	// STEP 2: Create a project.
	projectName := "E2E Workflow Project"

	projectResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		"/api/v1/projects",
		adminToken,
		"",
		map[string]any{
			"manager_id":  env.managerA.ID.String(),
			"name":        projectName,
			"description": "Created by the end-to-end workflow test",
			"status":      "ACTIVE",
			"priority":    "MEDIUM",
		},
	)

	if projectResponse.Code != http.StatusCreated {
		t.Fatalf(
			"create project: expected 201, got %d: %s",
			projectResponse.Code,
			projectResponse.Body.String(),
		)
	}

	createdProject, err := env.client.Project.Query().
		Where(
			projectmodel.Name(projectName),
			projectmodel.TenantIDEQ(env.tenantA.ID),
		).
		Only(ctx)
	if err != nil {
		t.Fatalf("find created project: %v", err)
	}

	projectPath := "/api/v1/projects/" + createdProject.ID.String()

	// STEP 3: Add the team member through the real membership API.
	memberAddResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		projectPath+"/members",
		adminToken,
		"",
		map[string]any{
			"user_id": env.memberA.ID.String(),
		},
	)

	if memberAddResponse.Code != http.StatusCreated {
		t.Fatalf(
			"add team member through API: expected 201, got %d: %s",
			memberAddResponse.Code,
			memberAddResponse.Body.String(),
		)
	}

	// Verify membership through the real list-members API.
	memberListResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		projectPath+"/members",
		adminToken,
		"",
		nil,
	)

	if memberListResponse.Code != http.StatusOK {
		t.Fatalf(
			"list project members: expected 200, got %d: %s",
			memberListResponse.Code,
			memberListResponse.Body.String(),
		)
	}

	var memberListResult struct {
		Members []struct {
			UserID string `json:"user_id"`
		} `json:"members"`
		Total int `json:"total"`
	}

	if err := json.Unmarshal(
		memberListResponse.Body.Bytes(),
		&memberListResult,
	); err != nil {
		t.Fatalf("decode project member list: %v", err)
	}

	if memberListResult.Total != 1 || len(memberListResult.Members) != 1 {
		t.Fatalf(
			"expected one project member, got total=%d members=%d",
			memberListResult.Total,
			len(memberListResult.Members),
		)
	}

	if memberListResult.Members[0].UserID != env.memberA.ID.String() {
		t.Fatal("membership API returned an unexpected user")
	}

	// STEP 4: Create a task without an assignee.
	taskTitle := "E2E Workflow Task"

	taskCreateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		"/api/v1/tasks",
		adminToken,
		"",
		map[string]any{
			"project_id":  createdProject.ID.String(),
			"title":       taskTitle,
			"description": "Created by the end-to-end workflow test",
			"status":      "TODO",
			"priority":    "LOW",
		},
	)

	if taskCreateResponse.Code != http.StatusCreated {
		t.Fatalf(
			"create task: expected 201, got %d: %s",
			taskCreateResponse.Code,
			taskCreateResponse.Body.String(),
		)
	}

	createdTask, err := env.client.Task.Query().
		Where(
			taskmodel.Title(taskTitle),
			taskmodel.TenantIDEQ(env.tenantA.ID),
		).
		Only(ctx)
	if err != nil {
		t.Fatalf("find created task: %v", err)
	}

	taskPath := "/api/v1/tasks/" + createdTask.ID.String()

	// STEP 5: Assign the project member to the task.
	assignResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPut,
		taskPath,
		adminToken,
		"",
		map[string]any{
			"title":       taskTitle,
			"description": "Assigned to a project team member",
			"assignee_id": env.memberA.ID.String(),
			"status":      "TODO",
			"priority":    "LOW",
		},
	)

	if assignResponse.Code != http.StatusOK {
		t.Fatalf(
			"assign team member: expected 200, got %d: %s",
			assignResponse.Code,
			assignResponse.Body.String(),
		)
	}

	assignedTask, err := env.client.Task.Get(ctx, createdTask.ID)
	if err != nil {
		t.Fatalf("read assigned task: %v", err)
	}

	if assignedTask.AssigneeID == nil {
		t.Fatal("task has no assigned member after assignment")
	}

	if *assignedTask.AssigneeID != env.memberA.ID {
		t.Fatalf(
			"expected assignee %s, got %s",
			env.memberA.ID,
			*assignedTask.AssigneeID,
		)
	}

	// STEP 6: Update the task status.
	statusResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPut,
		taskPath,
		adminToken,
		"",
		map[string]any{
			"title":       taskTitle,
			"description": "Assigned task with updated status",
			"assignee_id": env.memberA.ID.String(),
			"status":      "IN_PROGRESS",
			"priority":    "HIGH",
		},
	)

	if statusResponse.Code != http.StatusOK {
		t.Fatalf(
			"update task status: expected 200, got %d: %s",
			statusResponse.Code,
			statusResponse.Body.String(),
		)
	}

	// Verify the final persisted state.
	finalTask, err := env.client.Task.Get(ctx, createdTask.ID)
	if err != nil {
		t.Fatalf("read final task state: %v", err)
	}

	if finalTask.Status != taskmodel.Status("IN_PROGRESS") {
		t.Fatalf(
			"expected status IN_PROGRESS, got %s",
			finalTask.Status,
		)
	}

	if finalTask.AssigneeID == nil ||
		*finalTask.AssigneeID != env.memberA.ID {
		t.Fatal("final task does not retain the expected assignee")
	}

	t.Log("Workflow completed successfully:")
	t.Log("1. Admin logged in")
	t.Log("2. Project created")
	t.Log("3. Team member added through the membership API")
	t.Log("4. Project members retrieved through the membership API")
	t.Log("5. Task created")
	t.Log("6. Team member assigned to task")
	t.Log("7. Task status updated to IN_PROGRESS")
}
