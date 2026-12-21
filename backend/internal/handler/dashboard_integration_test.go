package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	projectmodel "github.com/projectsphere/backend/ent/project"
	taskmodel "github.com/projectsphere/backend/ent/task"
)

func TestTeamMemberDashboardCountsOnlyOwnAssignedTasks(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	// Create another Team Member in Tenant A.
	otherMemberA := createTestUser(
		t,
		env.client,
		env.tenantA.ID,
		"other-member-a@test.local",
		"TEAM_MEMBER",
	)

	// Create a Team Member in Tenant B.
	memberB := createTestUser(
		t,
		env.client,
		env.tenantB.ID,
		"member-b@test.local",
		"TEAM_MEMBER",
	)

	// Create a project in Tenant A.
	projectA, err := env.client.Project.Create().
		SetTenantID(env.tenantA.ID).
		SetManagerID(env.managerA.ID).
		SetName("Dashboard Test Project").
		SetStatus(projectmodel.Status("ACTIVE")).
		SetPriority(projectmodel.Priority("MEDIUM")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Tenant A project: %v", err)
	}

	pastDue := time.Now().Add(-24 * time.Hour)
	futureDue := time.Now().Add(24 * time.Hour)

	// Two tasks assigned to the authenticated Team Member.
	createDashboardTestTask(
		t, env.client, env.tenantA.ID, projectA.ID,
		env.adminA.ID, env.memberA.ID,
		"Member TODO task", taskmodel.StatusTODO, pastDue,
	)

	createDashboardTestTask(
		t, env.client, env.tenantA.ID, projectA.ID,
		env.adminA.ID, env.memberA.ID,
		"Member In Progress task", taskmodel.StatusIN_PROGRESS, futureDue,
	)

	createDashboardTestTask(
		t, env.client, env.tenantA.ID, projectA.ID,
		env.adminA.ID, env.memberA.ID,
		"Member Done task", taskmodel.StatusDONE, pastDue,
	)

	// A task belonging to another member in the same tenant.
	createDashboardTestTask(
		t, env.client, env.tenantA.ID, projectA.ID,
		env.adminA.ID, otherMemberA.ID,
		"Other Member Review task", taskmodel.StatusREVIEW, pastDue,
	)

	// A task belonging to another tenant.
	createDashboardTestTask(
		t, env.client, env.tenantB.ID, env.projectB.ID,
		env.adminB.ID, memberB.ID,
		"Tenant B TODO task", taskmodel.StatusTODO, pastDue,
	)

	// Check dashboard access for all three supported workspace roles.
	roleChecks := []struct {
		name    string
		account *ent.User
		tenant  uuid.UUID
	}{
		{
			name:    "Organization Admin",
			account: env.adminA,
			tenant:  env.tenantA.ID,
		},
		{
			name:    "Project Manager",
			account: env.managerA,
			tenant:  env.tenantA.ID,
		},
		{
			name:    "Team Member",
			account: env.memberA,
			tenant:  env.tenantA.ID,
		},
	}

	for _, check := range roleChecks {
		t.Run(check.name+" dashboard access", func(t *testing.T) {
			token := tokenForUser(
				t,
				check.account,
				check.tenant.String(),
			)

			recorder := performSecurityRequest(
				t,
				env.router,
				http.MethodGet,
				"/api/v1/dashboard",
				token,
				"",
				nil,
			)

			if recorder.Code != http.StatusOK {
				t.Fatalf(
					"expected dashboard status 200, got %d: %s",
					recorder.Code,
					recorder.Body.String(),
				)
			}
		})
	}

	// Retrieve the Team Member dashboard.
	memberToken := tokenForUser(
		t,
		env.memberA,
		env.tenantA.ID.String(),
	)

	recorder := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		"/api/v1/dashboard",
		memberToken,
		"",
		nil,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"Team Member dashboard: expected 200, got %d: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	var response struct {
		Dashboard struct {
			TotalTasks      int `json:"total_tasks"`
			TodoTasks       int `json:"todo_tasks"`
			InProgressTasks int `json:"in_progress_tasks"`
			ReviewTasks     int `json:"review_tasks"`
			DoneTasks       int `json:"done_tasks"`
			OverdueTasks    int `json:"overdue_tasks"`
		} `json:"dashboard"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode Team Member dashboard response: %v", err)
	}

	stats := response.Dashboard

	// Only the three tasks assigned to memberA must be counted.
	expected := map[string]int{
		"total_tasks":       3,
		"todo_tasks":        1,
		"in_progress_tasks": 1,
		"review_tasks":      0,
		"done_tasks":        1,
		"overdue_tasks":     1,
	}

	actual := map[string]int{
		"total_tasks":       stats.TotalTasks,
		"todo_tasks":        stats.TodoTasks,
		"in_progress_tasks": stats.InProgressTasks,
		"review_tasks":      stats.ReviewTasks,
		"done_tasks":        stats.DoneTasks,
		"overdue_tasks":     stats.OverdueTasks,
	}

	for key, expectedValue := range expected {
		if actual[key] != expectedValue {
			t.Errorf(
				"%s: expected %d, got %d",
				key,
				expectedValue,
				actual[key],
			)
		}
	}

	t.Log("Team Member dashboard integration checks passed:")
	t.Log("1. Team Member dashboard access allowed")
	t.Log("2. Organization Admin dashboard access preserved")
	t.Log("3. Project Manager dashboard access preserved")
	t.Log("4. Only tasks assigned to the authenticated member counted")
	t.Log("5. Other members' tasks excluded")
	t.Log("6. Other tenants' tasks excluded")
	t.Log("7. Overdue completed tasks excluded")
}

func createDashboardTestTask(
	t *testing.T,
	client *ent.Client,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	creatorID uuid.UUID,
	assigneeID uuid.UUID,
	title string,
	status taskmodel.Status,
	dueDate time.Time,
) {
	t.Helper()

	builder := client.Task.Create().
		SetTenantID(tenantID).
		SetProjectID(projectID).
		SetCreatedByID(creatorID).
		SetAssigneeID(assigneeID).
		SetTitle(title).
		SetStatus(status).
		SetPriority(taskmodel.Priority("MEDIUM"))

	if !dueDate.IsZero() {
		builder.SetDueDate(dueDate)
	}

	if _, err := builder.Save(context.Background()); err != nil {
		t.Fatalf("create dashboard test task %q: %v", title, err)
	}
}
