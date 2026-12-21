package handler

import (
	"context"
	"net/http"
	"testing"

	projectmodel "github.com/projectsphere/backend/ent/project"
	taskmodel "github.com/projectsphere/backend/ent/task"
)

func TestTeamMemberCanUpdateOnlyAssignedTaskStatus(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	// Create a project belonging to Tenant A.
	project, err := env.client.Project.Create().
		SetTenantID(env.tenantA.ID).
		SetManagerID(env.managerA.ID).
		SetName("Task Status Security Test").
		SetStatus(projectmodel.Status("ACTIVE")).
		SetPriority(projectmodel.Priority("MEDIUM")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create test project: %v", err)
	}

	// Assign the task to the first Team Member.
	originalTask, err := env.client.Task.Create().
		SetTenantID(env.tenantA.ID).
		SetProjectID(project.ID).
		SetCreatedByID(env.adminA.ID).
		SetAssigneeID(env.memberA.ID).
		SetTitle("Original task title").
		SetDescription("Original task description").
		SetStatus(taskmodel.Status("TODO")).
		SetPriority(taskmodel.Priority("LOW")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create assigned task: %v", err)
	}

	taskPath := "/api/v1/tasks/" + originalTask.ID.String()

	memberToken := tokenForUser(
		t,
		env.memberA,
		env.tenantA.ID.String(),
	)

	// TEST 1: The assigned Team Member can update the status.
	updateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		taskPath+"/status",
		memberToken,
		"",
		map[string]any{
			"status": "IN_PROGRESS",
		},
	)

	if updateResponse.Code != http.StatusOK {
		t.Fatalf(
			"assigned member status update: expected 200, got %d: %s",
			updateResponse.Code,
			updateResponse.Body.String(),
		)
	}

	updatedTask, err := env.client.Task.Get(ctx, originalTask.ID)
	if err != nil {
		t.Fatalf("read updated task: %v", err)
	}

	if updatedTask.Status != taskmodel.Status("IN_PROGRESS") {
		t.Fatalf(
			"expected IN_PROGRESS, got %s",
			updatedTask.Status,
		)
	}

	// Ensure other task fields were not modified.
	if updatedTask.Title != "Original task title" {
		t.Fatalf("task title changed unexpectedly: %s", updatedTask.Title)
	}

	if updatedTask.Description != "Original task description" {
		t.Fatal("task description changed unexpectedly")
	}

	if updatedTask.Priority != taskmodel.Priority("LOW") {
		t.Fatalf("task priority changed unexpectedly: %s", updatedTask.Priority)
	}

	if updatedTask.AssigneeID == nil ||
		*updatedTask.AssigneeID != env.memberA.ID {
		t.Fatal("task assignee changed unexpectedly")
	}

	// Create another Team Member in the same tenant.
	otherMember := createTestUser(
		t,
		env.client,
		env.tenantA.ID,
		"other-member@test.local",
		"TEAM_MEMBER",
	)

	otherMemberToken := tokenForUser(
		t,
		otherMember,
		env.tenantA.ID.String(),
	)

	// TEST 2: Another Team Member cannot update this task.
	otherMemberResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		taskPath+"/status",
		otherMemberToken,
		"",
		map[string]any{
			"status": "DONE",
		},
	)

	if otherMemberResponse.Code != http.StatusForbidden {
		t.Fatalf(
			"another member: expected 403, got %d: %s",
			otherMemberResponse.Code,
			otherMemberResponse.Body.String(),
		)
	}

	// TEST 3: Project Managers cannot use the Team Member endpoint.
	managerToken := tokenForUser(
		t,
		env.managerA,
		env.tenantA.ID.String(),
	)

	managerResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		taskPath+"/status",
		managerToken,
		"",
		map[string]any{
			"status": "REVIEW",
		},
	)

	if managerResponse.Code != http.StatusForbidden {
		t.Fatalf(
			"Project Manager: expected 403, got %d: %s",
			managerResponse.Code,
			managerResponse.Body.String(),
		)
	}

	// TEST 4: Organization Admins cannot use this Team Member endpoint.
	adminToken := tokenForUser(
		t,
		env.adminA,
		env.tenantA.ID.String(),
	)

	adminResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		taskPath+"/status",
		adminToken,
		"",
		map[string]any{
			"status": "DONE",
		},
	)

	if adminResponse.Code != http.StatusForbidden {
		t.Fatalf(
			"Organization Admin: expected 403, got %d: %s",
			adminResponse.Code,
			adminResponse.Body.String(),
		)
	}

	// TEST 5: Extra task fields must be rejected.
	extraFieldsResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		taskPath+"/status",
		memberToken,
		"",
		map[string]any{
			"status": "DONE",
			"title":  "Unauthorized title change",
		},
	)

	if extraFieldsResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"extra fields: expected 400, got %d: %s",
			extraFieldsResponse.Code,
			extraFieldsResponse.Body.String(),
		)
	}

	// TEST 6: A Team Member cannot update a task from another tenant.
	foreignTaskPath := "/api/v1/tasks/" + env.taskB.ID.String()

	foreignResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPatch,
		foreignTaskPath+"/status",
		memberToken,
		"",
		map[string]any{
			"status": "DONE",
		},
	)

	if foreignResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant status update: expected 404, got %d: %s",
			foreignResponse.Code,
			foreignResponse.Body.String(),
		)
	}

	// Verify that the original task remains unchanged after
	// all rejected requests.
	finalTask, err := env.client.Task.Get(ctx, originalTask.ID)
	if err != nil {
		t.Fatalf("read final task: %v", err)
	}

	if finalTask.Status != taskmodel.Status("IN_PROGRESS") {
		t.Fatalf(
			"rejected request modified status: expected IN_PROGRESS, got %s",
			finalTask.Status,
		)
	}

	if finalTask.Title != "Original task title" {
		t.Fatal("rejected request modified the task title")
	}

	t.Log("Team Member task status security tests passed:")
	t.Log("1. Assigned member updated task status")
	t.Log("2. Another member was denied")
	t.Log("3. Project Manager was denied")
	t.Log("4. Organization Admin was denied")
	t.Log("5. Additional task fields were rejected")
	t.Log("6. Cross-tenant task access was denied")
}
