package handler

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	notificationmodel "github.com/projectsphere/backend/ent/notification"
	projectmodel "github.com/projectsphere/backend/ent/project"
	taskmodel "github.com/projectsphere/backend/ent/task"
)

// getTaskAssignmentNotifications retrieves notifications belonging
// to a particular user inside a tenant.
func getTaskAssignmentNotifications(
	t *testing.T,
	env *securityTestEnv,
	tenantID uuid.UUID,
	userID uuid.UUID,
) []*ent.Notification {
	t.Helper()

	notifications, err := env.client.Notification.Query().
		Where(
			notificationmodel.TenantIDEQ(tenantID),
			notificationmodel.UserIDEQ(userID),
		).
		All(context.Background())

	if err != nil {
		t.Fatalf("retrieve task assignment notifications: %v", err)
	}

	return notifications
}

// TestTaskAssignmentNotificationsIntegration verifies automatic
// notifications for task creation, reassignment, and ordinary updates.
func TestTaskAssignmentNotificationsIntegration(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	adminToken := tokenForUser(
		t,
		env.adminA,
		env.tenantA.ID.String(),
	)

	// Create another Team Member in Tenant A.
	memberB := createTestUser(
		t,
		env.client,
		env.tenantA.ID,
		"member-b@test.local",
		"TEAM_MEMBER",
	)

	// --------------------------------------------------
	// 1. Create a project.
	// --------------------------------------------------

	projectName := "Task Assignment Notification Project"

	projectCreateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		"/api/v1/projects",
		adminToken,
		"",
		map[string]any{
			"manager_id":  env.managerA.ID.String(),
			"name":        projectName,
			"description": "Project for notification integration testing",
			"status":      "ACTIVE",
			"priority":    "MEDIUM",
		},
	)

	if projectCreateResponse.Code != http.StatusCreated {
		t.Fatalf(
			"create project: expected 201, got %d: %s",
			projectCreateResponse.Code,
			projectCreateResponse.Body.String(),
		)
	}

	projectRecord, err := env.client.Project.Query().
		Where(
			projectmodel.Name(projectName),
			projectmodel.TenantIDEQ(env.tenantA.ID),
		).
		Only(ctx)

	if err != nil {
		t.Fatalf("find created project: %v", err)
	}

	// --------------------------------------------------
	// 2. Add both Team Members to the project.
	// --------------------------------------------------

	members := []*ent.User{
		env.memberA,
		memberB,
	}

	for _, member := range members {
		addMemberResponse := performSecurityRequest(
			t,
			env.router,
			http.MethodPost,
			"/api/v1/projects/"+projectRecord.ID.String()+"/members",
			adminToken,
			"",
			map[string]any{
				"user_id": member.ID.String(),
			},
		)

		if addMemberResponse.Code < http.StatusOK ||
			addMemberResponse.Code >= http.StatusMultipleChoices {

			t.Fatalf(
				"add project member %s: expected successful response, got %d: %s",
				member.Email,
				addMemberResponse.Code,
				addMemberResponse.Body.String(),
			)
		}
	}

	// --------------------------------------------------
	// 3. Create a task assigned to Member A.
	// --------------------------------------------------

	taskTitle := "Notification Integration Task"

	taskCreateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		"/api/v1/tasks",
		adminToken,
		"",
		map[string]any{
			"project_id":  projectRecord.ID.String(),
			"title":       taskTitle,
			"description": "Initially assigned to Member A",
			"assignee_id": env.memberA.ID.String(),
			"status":      "TODO",
			"priority":    "LOW",
		},
	)

	if taskCreateResponse.Code != http.StatusCreated {
		t.Fatalf(
			"create assigned task: expected 201, got %d: %s",
			taskCreateResponse.Code,
			taskCreateResponse.Body.String(),
		)
	}

	createdTask, err := env.client.Task.Query().
		Where(
			taskmodel.TenantIDEQ(env.tenantA.ID),
			taskmodel.Title(taskTitle),
		).
		Only(ctx)

	if err != nil {
		t.Fatalf("find created task: %v", err)
	}

	if createdTask.AssigneeID == nil ||
		*createdTask.AssigneeID != env.memberA.ID {

		t.Fatal("created task was not assigned to Member A")
	}

	// --------------------------------------------------
	// 4. Verify the task creation notification.
	// --------------------------------------------------

	memberANotifications := getTaskAssignmentNotifications(
		t,
		env,
		env.tenantA.ID,
		env.memberA.ID,
	)

	if len(memberANotifications) != 1 {
		t.Fatalf(
			"expected 1 notification for Member A after task creation, got %d",
			len(memberANotifications),
		)
	}

	creationNotification := memberANotifications[0]

	if creationNotification.Title != "New Task Assigned" {
		t.Fatalf(
			"expected title %q, got %q",
			"New Task Assigned",
			creationNotification.Title,
		)
	}

	expectedCreationMessage :=
		"You have been assigned a new task: " + taskTitle

	if creationNotification.Message != expectedCreationMessage {
		t.Fatalf(
			"unexpected task creation notification message: %q",
			creationNotification.Message,
		)
	}

	if creationNotification.TenantID != env.tenantA.ID ||
		creationNotification.UserID != env.memberA.ID {

		t.Fatal("task creation notification has incorrect ownership")
	}

	if creationNotification.IsRead {
		t.Fatal("new task creation notification should initially be unread")
	}

	memberBNotifications := getTaskAssignmentNotifications(
		t,
		env,
		env.tenantA.ID,
		memberB.ID,
	)

	if len(memberBNotifications) != 0 {
		t.Fatal("Member B received a notification before being assigned")
	}

	// --------------------------------------------------
	// 5. Reassign the task from Member A to Member B.
	// --------------------------------------------------

	taskPath := "/api/v1/tasks/" + createdTask.ID.String()

	reassignmentResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPut,
		taskPath,
		adminToken,
		"",
		map[string]any{
			"title":       taskTitle,
			"description": "Reassigned to Member B",
			"assignee_id": memberB.ID.String(),
			"status":      "TODO",
			"priority":    "LOW",
		},
	)

	if reassignmentResponse.Code != http.StatusOK {
		t.Fatalf(
			"reassign task: expected 200, got %d: %s",
			reassignmentResponse.Code,
			reassignmentResponse.Body.String(),
		)
	}

	updatedTask, err := env.client.Task.Get(ctx, createdTask.ID)
	if err != nil {
		t.Fatalf("retrieve reassigned task: %v", err)
	}

	if updatedTask.AssigneeID == nil ||
		*updatedTask.AssigneeID != memberB.ID {

		t.Fatal("task was not reassigned to Member B")
	}

	// --------------------------------------------------
	// 6. Verify reassignment notification for Member B.
	// --------------------------------------------------

	memberBNotifications = getTaskAssignmentNotifications(
		t,
		env,
		env.tenantA.ID,
		memberB.ID,
	)

	if len(memberBNotifications) != 1 {
		t.Fatalf(
			"expected 1 reassignment notification for Member B, got %d",
			len(memberBNotifications),
		)
	}

	reassignmentNotification := memberBNotifications[0]

	if reassignmentNotification.Title != "Task Assigned" {
		t.Fatalf(
			"expected title %q, got %q",
			"Task Assigned",
			reassignmentNotification.Title,
		)
	}

	expectedReassignmentMessage :=
		"You have been assigned the task: " + taskTitle

	if reassignmentNotification.Message != expectedReassignmentMessage {
		t.Fatalf(
			"unexpected reassignment notification message: %q",
			reassignmentNotification.Message,
		)
	}

	if reassignmentNotification.TenantID != env.tenantA.ID ||
		reassignmentNotification.UserID != memberB.ID {

		t.Fatal("reassignment notification has incorrect ownership")
	}

	if reassignmentNotification.IsRead {
		t.Fatal("new reassignment notification should initially be unread")
	}

	// Member A should retain the original creation notification.
	memberANotifications = getTaskAssignmentNotifications(
		t,
		env,
		env.tenantA.ID,
		env.memberA.ID,
	)

	if len(memberANotifications) != 1 {
		t.Fatalf(
			"expected Member A to retain exactly 1 notification, got %d",
			len(memberANotifications),
		)
	}

	// --------------------------------------------------
	// 7. Update task fields without changing the assignee.
	// --------------------------------------------------

	ordinaryUpdateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPut,
		taskPath,
		adminToken,
		"",
		map[string]any{
			"title":       taskTitle,
			"description": "Updated description without reassignment",
			"assignee_id": memberB.ID.String(),
			"status":      "IN_PROGRESS",
			"priority":    "HIGH",
		},
	)

	if ordinaryUpdateResponse.Code != http.StatusOK {
		t.Fatalf(
			"ordinary task update: expected 200, got %d: %s",
			ordinaryUpdateResponse.Code,
			ordinaryUpdateResponse.Body.String(),
		)
	}

	// --------------------------------------------------
	// 8. Verify that ordinary updates do not create
	//    duplicate assignment notifications.
	// --------------------------------------------------

	memberBAfterUpdate := getTaskAssignmentNotifications(
		t,
		env,
		env.tenantA.ID,
		memberB.ID,
	)

	if len(memberBAfterUpdate) != 1 {
		t.Fatalf(
			"expected Member B to retain exactly 1 notification after ordinary update, got %d",
			len(memberBAfterUpdate),
		)
	}

	memberAAfterUpdate := getTaskAssignmentNotifications(
		t,
		env,
		env.tenantA.ID,
		env.memberA.ID,
	)

	if len(memberAAfterUpdate) != 1 {
		t.Fatalf(
			"expected Member A to retain exactly 1 notification, got %d",
			len(memberAAfterUpdate),
		)
	}

	t.Log("Task creation notification verified")
	t.Log("Task reassignment notification verified")
	t.Log("Notification ownership verified")
	t.Log("Ordinary task update did not create duplicate notification")
}
