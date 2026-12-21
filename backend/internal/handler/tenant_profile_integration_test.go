package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/auditlog"
	"github.com/projectsphere/backend/ent/tenant"
)

const organizationProfilePath = "/api/v1/organization/profile"

func TestOrganizationProfileGetAndUpdateIntegration(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	adminAToken := tokenForUser(
		t,
		env.adminA,
		env.tenantA.ID.String(),
	)

	// 1. Retrieve Tenant A's organization profile.
	getResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		organizationProfilePath,
		adminAToken,
		"",
		nil,
	)

	if getResponse.Code != http.StatusOK {
		t.Fatalf(
			"get organization profile: expected 200, got %d: %s",
			getResponse.Code,
			getResponse.Body.String(),
		)
	}

	var getResult struct {
		Tenant struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			Slug         string `json:"slug"`
			ContactEmail string `json:"contact_email"`
			Status       string `json:"status"`
		} `json:"tenant"`
	}

	if err := json.Unmarshal(getResponse.Body.Bytes(), &getResult); err != nil {
		t.Fatalf("decode organization profile: %v", err)
	}

	if getResult.Tenant.ID != env.tenantA.ID.String() {
		t.Fatalf(
			"expected Tenant A ID %s, got %s",
			env.tenantA.ID,
			getResult.Tenant.ID,
		)
	}

	if getResult.Tenant.Name != env.tenantA.Name {
		t.Fatalf(
			"expected organization name %q, got %q",
			env.tenantA.Name,
			getResult.Tenant.Name,
		)
	}

	// 2. Update the authenticated organization's profile.
	// The tenant_id field is deliberately included to verify that
	// a client cannot choose another tenant through the request body.
	updateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPut,
		organizationProfilePath,
		adminAToken,
		"",
		map[string]any{
			"name":          "Tenant A Updated",
			"contact_email": "updated-a@test.local",
			"tenant_id":     env.tenantB.ID.String(),
		},
	)

	if updateResponse.Code != http.StatusOK {
		t.Fatalf(
			"update organization profile: expected 200, got %d: %s",
			updateResponse.Code,
			updateResponse.Body.String(),
		)
	}

	var updateResult struct {
		Tenant struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			Slug         string `json:"slug"`
			ContactEmail string `json:"contact_email"`
			Status       string `json:"status"`
		} `json:"tenant"`
	}

	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updateResult); err != nil {
		t.Fatalf("decode updated organization profile: %v", err)
	}

	if updateResult.Tenant.Name != "Tenant A Updated" {
		t.Errorf(
			"expected updated name, got %q",
			updateResult.Tenant.Name,
		)
	}

	if updateResult.Tenant.ContactEmail != "updated-a@test.local" {
		t.Errorf(
			"expected updated contact email, got %q",
			updateResult.Tenant.ContactEmail,
		)
	}

	if updateResult.Tenant.ID != env.tenantA.ID.String() {
		t.Errorf(
			"expected Tenant A ID, got %s",
			updateResult.Tenant.ID,
		)
	}

	// 3. Verify Tenant A's changes persisted in PostgreSQL.
	persistedA, err := env.client.Tenant.Get(ctx, env.tenantA.ID)
	if err != nil {
		t.Fatalf("retrieve updated Tenant A: %v", err)
	}

	if persistedA.Name != "Tenant A Updated" {
		t.Errorf("Tenant A name was not persisted: %q", persistedA.Name)
	}

	if persistedA.ContactEmail != "updated-a@test.local" {
		t.Errorf(
			"Tenant A contact email was not persisted: %q",
			persistedA.ContactEmail,
		)
	}

	// The profile update must not modify slug or status.
	if persistedA.Slug != env.tenantA.Slug {
		t.Errorf(
			"Tenant A slug unexpectedly changed: %q",
			persistedA.Slug,
		)
	}

	if persistedA.Status != env.tenantA.Status {
		t.Errorf(
			"Tenant A status unexpectedly changed: %q",
			persistedA.Status,
		)
	}

	// 4. Verify Tenant B remains completely unchanged.
	persistedB, err := env.client.Tenant.Get(ctx, env.tenantB.ID)
	if err != nil {
		t.Fatalf("retrieve Tenant B: %v", err)
	}

	if persistedB.Name != "Tenant B" {
		t.Errorf(
			"Tenant B was modified unexpectedly: name=%q",
			persistedB.Name,
		)
	}

	if persistedB.ContactEmail != "tenant-b@test.local" {
		t.Errorf(
			"Tenant B contact email was modified unexpectedly: %q",
			persistedB.ContactEmail,
		)
	}

	// 5. Verify the profile update generated an audit log.
	auditEntries, err := env.client.AuditLog.Query().
		Where(
			auditlog.TenantIDEQ(env.tenantA.ID),
			auditlog.ActorIDEQ(env.adminA.ID),
			auditlog.ActionEQ("tenant_profile_updated"),
			auditlog.EntityTypeEQ("tenant"),
		).
		All(ctx)

	if err != nil {
		t.Fatalf("query organization profile audit logs: %v", err)
	}

	if len(auditEntries) == 0 {
		t.Fatal("expected an organization profile update audit log")
	}

	for _, entry := range auditEntries {
		if entry.EntityID != env.tenantA.ID.String() {
			t.Errorf(
				"unexpected audit entity ID: %s",
				entry.EntityID,
			)
		}
	}

	// 6. Tenant B's administrator must see Tenant B's own profile.
	adminBToken := tokenForUser(
		t,
		env.adminB,
		env.tenantB.ID.String(),
	)

	getTenantB := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		organizationProfilePath,
		adminBToken,
		"",
		nil,
	)

	if getTenantB.Code != http.StatusOK {
		t.Fatalf(
			"Tenant B profile: expected 200, got %d: %s",
			getTenantB.Code,
			getTenantB.Body.String(),
		)
	}

	var tenantBResult struct {
		Tenant struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"tenant"`
	}

	if err := json.Unmarshal(getTenantB.Body.Bytes(), &tenantBResult); err != nil {
		t.Fatalf("decode Tenant B profile: %v", err)
	}

	if tenantBResult.Tenant.ID != env.tenantB.ID.String() {
		t.Errorf(
			"Tenant B received an unexpected tenant ID: %s",
			tenantBResult.Tenant.ID,
		)
	}

	if tenantBResult.Tenant.Name != "Tenant B" {
		t.Errorf(
			"Tenant B received an unexpected organization name: %s",
			tenantBResult.Tenant.Name,
		)
	}

	t.Log("Organization Profile integration checks passed:")
	t.Log("1. Organization Admin can retrieve their profile")
	t.Log("2. Organization Admin can update name and contact email")
	t.Log("3. Profile changes persist in PostgreSQL")
	t.Log("4. Slug and status remain unchanged")
	t.Log("5. Client cannot select another tenant through the request body")
	t.Log("6. Other tenant's organization data remains unchanged")
	t.Log("7. Profile update creates an audit log")
	t.Log("8. Each organization sees its own profile")
}

func TestOrganizationProfileRejectsNonAdminRoles(t *testing.T) {
	env := newSecurityTestEnv(t)

	accounts := []struct {
		name    string
		account *ent.User
	}{
		{
			name:    "Project Manager",
			account: env.managerA,
		},
		{
			name:    "Team Member",
			account: env.memberA,
		},
	}

	for _, account := range accounts {
		t.Run(account.name, func(t *testing.T) {
			token := tokenForUser(
				t,
				account.account,
				env.tenantA.ID.String(),
			)

			getResponse := performSecurityRequest(
				t,
				env.router,
				http.MethodGet,
				organizationProfilePath,
				token,
				"",
				nil,
			)

			if getResponse.Code != http.StatusForbidden {
				t.Errorf(
					"GET profile: expected 403, got %d: %s",
					getResponse.Code,
					getResponse.Body.String(),
				)
			}

			updateResponse := performSecurityRequest(
				t,
				env.router,
				http.MethodPut,
				organizationProfilePath,
				token,
				"",
				map[string]any{
					"name":          "Unauthorized Update",
					"contact_email": "unauthorized@test.local",
				},
			)

			if updateResponse.Code != http.StatusForbidden {
				t.Errorf(
					"PUT profile: expected 403, got %d: %s",
					updateResponse.Code,
					updateResponse.Body.String(),
				)
			}
		})
	}

	// Confirm the original organization profile is unchanged.
	persisted, err := env.client.Tenant.Query().
		Where(tenant.ID(env.tenantA.ID)).
		Only(context.Background())

	if err != nil {
		t.Fatalf("retrieve Tenant A after authorization checks: %v", err)
	}

	if persisted.Name != "Tenant A" {
		t.Errorf(
			"organization name changed after unauthorized requests: %q",
			persisted.Name,
		)
	}

	if persisted.ContactEmail != "tenant-a@test.local" {
		t.Errorf(
			"organization email changed after unauthorized requests: %q",
			persisted.ContactEmail,
		)
	}
}
