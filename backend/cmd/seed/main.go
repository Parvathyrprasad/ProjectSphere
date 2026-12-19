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
	"github.com/projectsphere/backend/ent/taskcomment"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/ent/user"
	"github.com/projectsphere/backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	client, err := ent.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// Database migrations must be applied before running this seed program.
	if err := seed(ctx, client); err != nil {
		log.Fatalf("Seeding failed: %v", err)
	}

	printCreds()
	log.Println("ProjectSphere database seeding completed successfully")
}

// hashPassword securely hashes a password using bcrypt.
func hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	return string(hashed), nil
}

// upsertTenant creates a tenant if it does not already exist.
func upsertTenant(
	ctx context.Context,
	c *ent.Client,
	name string,
	slug string,
	email string,
) (*ent.Tenant, error) {

	t, err := c.Tenant.Query().
		Where(tenant.Slug(slug)).
		Only(ctx)

	if err == nil {
		return t, nil
	}

	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("querying tenant: %w", err)
	}

	t, err = c.Tenant.Create().
		SetName(name).
		SetSlug(slug).
		SetContactEmail(email).
		SetStatus("ACTIVE").
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf("creating tenant: %w", err)
	}

	return t, nil
}

// upsertUser creates a user if their email does not already exist.
func upsertUser(
	ctx context.Context,
	c *ent.Client,
	tenantID *uuid.UUID,
	email string,
	name string,
	role user.Role,
	password string,
) (*ent.User, error) {

	u, err := c.User.Query().
		Where(user.Email(email)).
		Only(ctx)

	if err == nil {
		return u, nil
	}

	if !ent.IsNotFound(err) {
		return nil, fmt.Errorf("querying user: %w", err)
	}

	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	builder := c.User.Create().
		SetEmail(email).
		SetFullName(name).
		SetPasswordHash(passwordHash).
		SetRole(role).
		SetIsActive(true)

	// Super Admin has no tenant.
	if tenantID != nil {
		builder.SetTenantID(*tenantID)
	}

	u, err = builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating user %s: %w", email, err)
	}

	return u, nil
}

// seed creates the Super Admin, tenants, users, projects,
// memberships, tasks and comments.
func seed(ctx context.Context, c *ent.Client) error {

	// 1. Create the platform Super Admin.
	_, err := upsertUser(
		ctx,
		c,
		nil,
		"super@projectsphere.local",
		"Super Admin",
		user.RoleSUPER_ADMIN,
		"Admin@123",
	)

	if err != nil {
		return err
	}

	// 2. Define two independent organizations.
	organizations := []struct {
		name  string
		slug  string
		email string
	}{
		{
			name:  "Acme Corp",
			slug:  "acme",
			email: "admin@acme.local",
		},
		{
			name:  "Globex Inc",
			slug:  "globex",
			email: "admin@globex.local",
		},
	}

	// Use only the values defined in the assessment schemas.
	statuses := []task.Status{
		"TODO",
		"IN_PROGRESS",
		"REVIEW",
		"DONE",
	}

	priorities := []task.Priority{
		"LOW",
		"MEDIUM",
		"HIGH",
	}

	// 3. Seed each organization independently.
	for _, org := range organizations {

		ten, err := upsertTenant(
			ctx,
			c,
			org.name,
			org.slug,
			org.email,
		)

		if err != nil {
			return err
		}

		// 4. Create the three tenant roles.
		admin, err := upsertUser(
			ctx,
			c,
			&ten.ID,
			"admin@"+org.slug+".local",
			org.name+" Admin",
			user.RoleORG_ADMIN,
			"Password@123",
		)
		if err != nil {
			return err
		}

		pm, err := upsertUser(
			ctx,
			c,
			&ten.ID,
			"pm@"+org.slug+".local",
			org.name+" Project Manager",
			user.RolePROJECT_MANAGER,
			"Password@123",
		)
		if err != nil {
			return err
		}

		member, err := upsertUser(
			ctx,
			c,
			&ten.ID,
			"member@"+org.slug+".local",
			org.name+" Team Member",
			user.RoleTEAM_MEMBER,
			"Password@123",
		)
		if err != nil {
			return err
		}

		// 5. Create two projects for each organization.
		projectNames := []string{
			org.name + " Website",
			org.name + " Mobile App",
		}

		for projectIndex, projectName := range projectNames {

			p, err := c.Project.Query().
				Where(
					project.TenantID(ten.ID),
					project.Name(projectName),
				).
				Only(ctx)

			if ent.IsNotFound(err) {
				p, err = c.Project.Create().
					SetTenantID(ten.ID).
					SetName(projectName).
					SetDescription("Seeded ProjectSphere project").
					SetStatus("ACTIVE").
					SetPriority("MEDIUM").
					SetManagerID(pm.ID).
					Save(ctx)

				if err != nil {
					return fmt.Errorf("creating project %s: %w", projectName, err)
				}
			} else if err != nil {
				return fmt.Errorf("querying project: %w", err)
			}

			// 6. Add the Project Manager and Team Member.
			members := []uuid.UUID{
				pm.ID,
				member.ID,
			}

			for _, memberID := range members {

				exists, err := c.ProjectMember.Query().
					Where(
						projectmember.TenantID(ten.ID),
						projectmember.ProjectID(p.ID),
						projectmember.UserID(memberID),
					).
					Exist(ctx)

				if err != nil {
					return err
				}

				if !exists {
					_, err := c.ProjectMember.Create().
						SetTenantID(ten.ID).
						SetProjectID(p.ID).
						SetUserID(memberID).
						Save(ctx)

					if err != nil {
						return fmt.Errorf("creating project membership: %w", err)
					}
				}
			}

			// 7. Create five tasks for each project.
			for j := 0; j < 5; j++ {

				title := fmt.Sprintf(
					"%s Task %d",
					projectName,
					j+1,
				)

				tk, err := c.Task.Query().
					Where(
						task.TenantID(ten.ID),
						task.ProjectID(p.ID),
						task.Title(title),
					).
					Only(ctx)

				if ent.IsNotFound(err) {

					status := statuses[(projectIndex+j)%len(statuses)]
					priority := priorities[(projectIndex+j)%len(priorities)]

					assigneeID := member.ID
					if j%2 == 0 {
						assigneeID = pm.ID
					}

					tk, err = c.Task.Create().
						SetTenantID(ten.ID).
						SetProjectID(p.ID).
						SetTitle(title).
						SetDescription("Seeded task for " + projectName).
						SetStatus(status).
						SetPriority(priority).
						SetAssigneeID(assigneeID).
						SetCreatedByID(admin.ID).
						Save(ctx)

					if err != nil {
						return fmt.Errorf("creating task %s: %w", title, err)
					}

				} else if err != nil {
					return fmt.Errorf("querying task: %w", err)
				}

				// 8. Create a comment if it does not already exist.
				commentBody := "Seeded comment on " + title

				commentExists, err := c.TaskComment.Query().
					Where(
						taskcomment.TenantID(ten.ID),
						taskcomment.TaskID(tk.ID),
						taskcomment.Body(commentBody),
					).
					Exist(ctx)

				if err != nil {
					return err
				}

				if !commentExists {
					_, err := c.TaskComment.Create().
						SetTenantID(ten.ID).
						SetTaskID(tk.ID).
						SetAuthorID(admin.ID).
						SetBody(commentBody).
						Save(ctx)

					if err != nil {
						return fmt.Errorf("creating task comment: %w", err)
					}
				}
			}
		}
	}

	return nil
}

// printCreds displays the local sample login credentials.
func printCreds() {

	fmt.Println()
	fmt.Println("========== PROJECTSPHERE SEED CREDENTIALS ==========")

	fmt.Println()
	fmt.Println("SUPER ADMIN")
	fmt.Println("Email    : super@projectsphere.local")
	fmt.Println("Password : Admin@123")

	for _, slug := range []string{"acme", "globex"} {

		fmt.Println()
		fmt.Printf("ORGANIZATION: %s\n", slug)

		fmt.Printf(
			"ORG ADMIN       : admin@%s.local / Password@123\n",
			slug,
		)

		fmt.Printf(
			"PROJECT MANAGER : pm@%s.local / Password@123\n",
			slug,
		)

		fmt.Printf(
			"TEAM MEMBER     : member@%s.local / Password@123\n",
			slug,
		)
	}

	fmt.Println()
	fmt.Println("====================================================")
}
