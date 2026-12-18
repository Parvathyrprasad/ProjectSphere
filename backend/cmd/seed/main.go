package main

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
         _ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/project"
	"github.com/projectsphere/backend/ent/projectmember"
	"github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/ent/user"
	"github.com/projectsphere/backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	client, err := ent.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("ent open: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("schema create: %v", err)
	}

	if err := seed(ctx, client); err != nil {
		log.Fatalf("seed: %v", err)
	}

	printCreds()
	log.Println("seed complete")
}

func hash(password string) string {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("hash: %v", err)
	}
	return string(b)
}

func upsertTenant(ctx context.Context, c *ent.Client, name, slug, email, phone string) (*ent.Tenant, error) {
	t, err := c.Tenant.Query().Where(tenant.Slug(slug)).Only(ctx)
	if err == nil {
		return t, nil
	}
	return c.Tenant.Create().
		SetName(name).
		SetSlug(slug).
		SetContactEmail(email).
		SetContactPhone(phone).
		SetStatus("ACTIVE").
		Save(ctx)
}

func upsertUser(ctx context.Context, c *ent.Client, tenantID *uuid.UUID, email, name string, role user.Role, password string) (*ent.User, error) {
	u, err := c.User.Query().Where(user.Email(email)).Only(ctx)
	if err == nil {
		return u, nil
	}
	b := c.User.Create().
		SetEmail(email).
		SetFullName(name).
		SetPasswordHash(hash(password)).
		SetRole(role).
		SetIsActive(true)
	if tenantID != nil {
		b = b.SetTenantID(*tenantID)
	}
	return b.Save(ctx)
}

func seed(ctx context.Context, c *ent.Client) error {
	if _, err := upsertUser(ctx, c, nil, "super@projectsphere.local", "Super Admin", user.RoleSUPER_ADMIN, "Admin@123"); err != nil {
		return err
	}

	tenants := []struct {
		name, slug, email, phone string
	}{
		{"Acme Corp", "acme", "admin@acme.local", "+1-555-0100"},
		{"Globex Inc", "globex", "admin@globex.local", "+1-555-0200"},
	}

	statuses := []task.Status{task.StatusTODO, task.StatusIN_PROGRESS, task.StatusIN_REVIEW, task.StatusDONE}
	priorities := []task.Priority{task.PriorityLOW, task.PriorityMEDIUM, task.PriorityHIGH, task.PriorityCRITICAL}

	for _, t := range tenants {
		ten, err := upsertTenant(ctx, c, t.name, t.slug, t.email, t.phone)
		if err != nil {
			return err
		}

		admin, err := upsertUser(ctx, c, &ten.ID, "admin@"+t.slug+".local", t.name+" Admin", user.RoleORG_ADMIN, "Password@123")
		if err != nil {
			return err
		}
		pm, err := upsertUser(ctx, c, &ten.ID, "pm@"+t.slug+".local", t.name+" PM", user.RolePROJECT_MANAGER, "Password@123")
		if err != nil {
			return err
		}
		member, err := upsertUser(ctx, c, &ten.ID, "member@"+t.slug+".local", t.name+" Member", user.RoleTEAM_MEMBER, "Password@123")
		if err != nil {
			return err
		}

		for i, pname := range []string{t.name + " Website", t.name + " Mobile App"} {
			p, err := c.Project.Query().Where(project.TenantID(ten.ID), project.Name(pname)).Only(ctx)
			if err != nil {
				p, err = c.Project.Create().
					SetTenantID(ten.ID).
					SetName(pname).
					SetDescription("Seeded project").
					SetStatus("ACTIVE").
					SetPriority("MEDIUM").
					SetManagerID(pm.ID).
					SetCreatedBy(admin.ID).
					Save(ctx)
				if err != nil {
					return err
				}
			}

			for _, uid := range []uuid.UUID{pm.ID, member.ID} {
				exists, _ := c.ProjectMember.Query().Where(
					projectmember.TenantID(ten.ID),
					projectmember.ProjectID(p.ID),
					projectmember.UserID(uid),
				).Exist(ctx)
				if !exists {
					if _, err := c.ProjectMember.Create().
						SetTenantID(ten.ID).
						SetProjectID(p.ID).
						SetUserID(uid).
						SetRoleInProject("MEMBER").
						Save(ctx); err != nil {
						return err
					}
				}
			}

			for j := 0; j < 5; j++ {
				title := fmt.Sprintf("%s Task %d", pname, j+1)
				exists, _ := c.Task.Query().Where(
					task.TenantID(ten.ID),
					task.ProjectID(p.ID),
					task.Title(title),
				).Exist(ctx)
				if exists {
					continue
				}
				status := statuses[(i+j)%len(statuses)]
				priority := priorities[(i+j)%len(priorities)]
				assignee := member.ID
				if j%2 == 0 {
					assignee = pm.ID
				}
				tk, err := c.Task.Create().
					SetTenantID(ten.ID).
					SetProjectID(p.ID).
					SetTitle(title).
					SetDescription("Seeded task for " + pname).
					SetStatus(status).
					SetPriority(priority).
					SetAssigneeID(assignee).
					SetCreatedBy(admin.ID).
					Save(ctx)
				if err != nil {
					return err
				}
				if _, err := c.Comment.Create().
					SetTenantID(ten.ID).
					SetTaskID(tk.ID).
					SetAuthorID(admin.ID).
					SetBody("Seeded comment on " + title).
					Save(ctx); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func printCreds() {
	fmt.Println("=== SEED CREDENTIALS ===")
	fmt.Println("SUPER_ADMIN          : super@projectsphere.local / Admin@123")
	for _, slug := range []string{"acme", "globex"} {
		fmt.Printf("ORG_ADMIN (%s)     : admin@%s.local / Password@123\n", slug, slug)
		fmt.Printf("PROJECT_MANAGER (%s): pm@%s.local / Password@123\n", slug, slug)
		fmt.Printf("TEAM_MEMBER (%s)   : member@%s.local / Password@123\n", slug, slug)
	}
	fmt.Println("=========================")
}