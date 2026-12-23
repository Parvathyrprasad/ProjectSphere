package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const (
	expectedDatabase = "projectsphere"

	initialBaselineVersion = "000000_initial_schema.sql"

	migrationLockID int64 = 8675309

	migrationTimeout = 10 * time.Minute
)

var legacyMigrationVersions = []string{
	"000001_align_existing_schema.sql",
	"000002_enforce_tenant_integrity.sql",
	"000003_add_tenant_indexes.sql",
	"000004_create_platform_settings.sql",
}

var requiredFinalTables = []string{
	"audit_logs",
	"notifications",
	"platform_settings",
	"project_members",
	"projects",
	"support_access_grants",
	"task_attachments",
	"task_comments",
	"tasks",
	"tenants",
	"users",
}

type Migration struct {
	Version string
	Content string
}

func main() {
	if err := runMigrations(); err != nil {
		log.Printf("Migration failed: %v", err)
		os.Exit(1)
	}

	log.Println("ProjectSphere migrations finished successfully.")
}

func runMigrations() error {
	// 1. Load environment variables.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using system environment variables.")
	}

	dsn := os.Getenv("DATABASE_URL")
	if strings.TrimSpace(dsn) == "" {
		return fmt.Errorf("DATABASE_URL is not configured")
	}

	// 2. Load migration files.
	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("loading migrations: %w", err)
	}

	log.Printf("Found %d migration file(s).", len(migrations))

	// 3. Connect to PostgreSQL.
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("opening PostgreSQL connection: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		migrationTimeout,
	)
	defer cancel()

	// Pin one connection for locking and migration execution.
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("obtaining database connection: %w", err)
	}
	defer conn.Close()

	if err := conn.PingContext(ctx); err != nil {
		return fmt.Errorf("PostgreSQL connection failed: %w", err)
	}

	// 4. Verify the target database.
	var databaseName string

	err = conn.QueryRowContext(
		ctx,
		"SELECT current_database()",
	).Scan(&databaseName)

	if err != nil {
		return fmt.Errorf("checking database name: %w", err)
	}

	if databaseName != expectedDatabase {
		return fmt.Errorf(
			"safety check failed: expected database %q, connected to %q",
			expectedDatabase,
			databaseName,
		)
	}

	log.Printf("Connected to verified database: %s", databaseName)

	// 5. Acquire an advisory lock.
	var lockAcquired bool

	err = conn.QueryRowContext(
		ctx,
		"SELECT pg_try_advisory_lock($1)",
		migrationLockID,
	).Scan(&lockAcquired)

	if err != nil {
		return fmt.Errorf("acquiring migration lock: %w", err)
	}

	if !lockAcquired {
		return fmt.Errorf(
			"another ProjectSphere migration process is already running",
		)
	}

	defer releaseMigrationLock(conn)

	log.Println("Migration lock acquired.")

	// 6. Inspect the database BEFORE creating migration history.
	//
	// This distinguishes an empty database from an existing database
	// that has not been registered with the migration runner.

	historyTableExisted, err := migrationHistoryTableExists(ctx, conn)
	if err != nil {
		return fmt.Errorf("checking migration history table: %w", err)
	}

	applicationTableCount, err := countApplicationTables(ctx, conn)
	if err != nil {
		return fmt.Errorf("checking existing application tables: %w", err)
	}

	if !historyTableExisted && applicationTableCount > 0 {
		return fmt.Errorf(
			"safety check failed: found %d existing application tables "+
				"without schema_migrations; refusing to initialize this database",
			applicationTableCount,
		)
	}

	// 7. Create migration history if necessary.
	_, err = conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)

	if err != nil {
		return fmt.Errorf("creating schema_migrations table: %w", err)
	}

	// 8. Handle the initial baseline safely.
	//
	// Fresh database:
	//     The baseline will execute normally.
	//
	// Existing fully migrated database:
	//     The baseline is recorded as adopted, not executed.
	//
	// Partially initialized database:
	//     Stop rather than guessing.

	if err := ensureBaselineCompatibility(
		ctx,
		conn,
		migrations,
		historyTableExisted,
		applicationTableCount,
	); err != nil {
		return err
	}

	// 9. Execute migrations in alphabetical order.
	for _, migration := range migrations {
		applied, err := isMigrationApplied(
			ctx,
			conn,
			migration.Version,
		)

		if err != nil {
			return fmt.Errorf(
				"checking migration %s: %w",
				migration.Version,
				err,
			)
		}

		if applied {
			log.Printf("Already applied: %s", migration.Version)
			continue
		}

		log.Printf("Applying migration: %s", migration.Version)

		if err := applyMigration(ctx, conn, migration); err != nil {
			return err
		}

		log.Printf("Successfully applied: %s", migration.Version)
	}

	log.Println("All database migrations completed successfully.")

	return nil
}

// migrationHistoryTableExists checks whether schema_migrations existed
// before this migration run started.
func migrationHistoryTableExists(
	ctx context.Context,
	conn *sql.Conn,
) (bool, error) {
	var exists bool

	err := conn.QueryRowContext(
		ctx,
		`
		SELECT to_regclass('public.schema_migrations') IS NOT NULL
		`,
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

// countApplicationTables counts public tables while excluding
// schema_migrations.
func countApplicationTables(
	ctx context.Context,
	conn *sql.Conn,
) (int, error) {
	var count int

	err := conn.QueryRowContext(
		ctx,
		`
		SELECT COUNT(*)
		FROM information_schema.tables
		WHERE table_schema = 'public'
		  AND table_type = 'BASE TABLE'
		  AND table_name <> 'schema_migrations'
		`,
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

// ensureBaselineCompatibility decides whether the initial baseline
// can run, must be adopted, or must be rejected.
func ensureBaselineCompatibility(
	ctx context.Context,
	conn *sql.Conn,
	migrations []Migration,
	historyTableExisted bool,
	applicationTableCount int,
) error {

	baselineExists := false

	for _, migration := range migrations {
		if migration.Version == initialBaselineVersion {
			baselineExists = true
			break
		}
	}

	// Preserve the existing runner behavior until the baseline
	// migration file is actually installed.
	if !baselineExists {
		return nil
	}

	baselineApplied, err := isMigrationApplied(
		ctx,
		conn,
		initialBaselineVersion,
	)
	if err != nil {
		return fmt.Errorf("checking initial baseline history: %w", err)
	}

	appliedCount, err := countMigrationRecords(ctx, conn)
	if err != nil {
		return fmt.Errorf("checking migration record count: %w", err)
	}

	// A recorded baseline with no application tables is inconsistent.
	if baselineApplied {
		if applicationTableCount == 0 {
			return fmt.Errorf(
				"safety check failed: baseline is recorded as applied, " +
					"but no application tables exist",
			)
		}

		return nil
	}

	// A genuinely empty database may receive the baseline.
	if applicationTableCount == 0 {
		if appliedCount != 0 {
			return fmt.Errorf(
				"safety check failed: migration history contains %d records, "+
					"but application tables are missing",
				appliedCount,
			)
		}

		return nil
	}

	// Existing application tables without migration history
	// must never receive the initial baseline.
	if !historyTableExisted {
		return fmt.Errorf(
			"safety check failed: existing application tables have no " +
				"migration history; refusing to execute the initial baseline",
		)
	}

	// A legacy database may adopt the new baseline only when
	// all four original migrations are already recorded.
	for _, version := range legacyMigrationVersions {
		applied, err := isMigrationApplied(
			ctx,
			conn,
			version,
		)

		if err != nil {
			return fmt.Errorf(
				"checking legacy migration %s: %w",
				version,
				err,
			)
		}

		if !applied {
			return fmt.Errorf(
				"safety check failed: existing database is missing legacy "+
					"migration %s; refusing to execute the initial baseline",
				version,
			)
		}
	}

	// Verify the expected final schema before adopting the baseline.
	if err := verifyFinalSchemaTables(ctx, conn); err != nil {
		return fmt.Errorf(
			"cannot adopt initial baseline: %w",
			err,
		)
	}

	// Record the baseline as adopted. Do NOT execute its SQL against
	// an existing database.
	if err := recordBaselineAdoption(ctx, conn); err != nil {
		return fmt.Errorf(
			"recording initial baseline adoption: %w",
			err,
		)
	}

	log.Printf(
		"Adopted initial baseline for an existing database; "+
			"baseline SQL was not executed: %s",
		initialBaselineVersion,
	)

	return nil
}

// countMigrationRecords returns the number of recorded migrations.
func countMigrationRecords(
	ctx context.Context,
	conn *sql.Conn,
) (int, error) {
	var count int

	err := conn.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM schema_migrations",
	).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

// verifyFinalSchemaTables confirms the expected final application
// tables exist before adopting the baseline.
func verifyFinalSchemaTables(
	ctx context.Context,
	conn *sql.Conn,
) error {
	for _, tableName := range requiredFinalTables {
		var exists bool

		err := conn.QueryRowContext(
			ctx,
			`
			SELECT EXISTS (
				SELECT 1
				FROM information_schema.tables
				WHERE table_schema = 'public'
				  AND table_type = 'BASE TABLE'
				  AND table_name = $1
			)
			`,
			tableName,
		).Scan(&exists)

		if err != nil {
			return fmt.Errorf(
				"checking table %s: %w",
				tableName,
				err,
			)
		}

		if !exists {
			return fmt.Errorf(
				"required final table %q is missing",
				tableName,
			)
		}
	}

	return nil
}

// recordBaselineAdoption records the baseline without executing
// baseline SQL against an existing database.
func recordBaselineAdoption(
	ctx context.Context,
	conn *sql.Conn,
) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf(
			"starting baseline adoption transaction: %w",
			err,
		)
	}

	_, err = tx.ExecContext(
		ctx,
		`
		INSERT INTO schema_migrations (version)
		VALUES ($1)
		ON CONFLICT (version) DO NOTHING
		`,
		initialBaselineVersion,
	)

	if err != nil {
		return rollbackWithError(
			tx,
			fmt.Errorf("recording baseline adoption: %w", err),
		)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"committing baseline adoption: %w",
			err,
		)
	}

	return nil
}

// loadMigrations reads and validates all SQL migration files.
func loadMigrations() ([]Migration, error) {
	files, err := filepath.Glob(
		filepath.Join("migrations", "*.sql"),
	)

	if err != nil {
		return nil, fmt.Errorf("finding SQL files: %w", err)
	}

	sort.Strings(files)

	if len(files) == 0 {
		return nil, fmt.Errorf("no SQL migration files found")
	}

	migrations := make([]Migration, 0, len(files))

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf(
				"reading %s: %w",
				file,
				err,
			)
		}

		sqlContent := strings.TrimSpace(string(content))

		if sqlContent == "" {
			return nil, fmt.Errorf(
				"migration file %s is empty",
				filepath.Base(file),
			)
		}

		migrations = append(migrations, Migration{
			Version: filepath.Base(file),
			Content: sqlContent,
		})
	}

	return migrations, nil
}

// isMigrationApplied checks whether a migration is already recorded.
func isMigrationApplied(
	ctx context.Context,
	conn *sql.Conn,
	version string,
) (bool, error) {
	var applied bool

	err := conn.QueryRowContext(
		ctx,
		`
		SELECT EXISTS (
			SELECT 1
			FROM schema_migrations
			WHERE version = $1
		)
		`,
		version,
	).Scan(&applied)

	if err != nil {
		return false, err
	}

	return applied, nil
}

// applyMigration executes one migration and records it in the same
// transaction.
func applyMigration(
	ctx context.Context,
	conn *sql.Conn,
	migration Migration,
) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf(
			"starting transaction for %s: %w",
			migration.Version,
			err,
		)
	}

	// Execute the migration SQL.
	_, err = tx.ExecContext(ctx, migration.Content)
	if err != nil {
		return rollbackWithError(
			tx,
			fmt.Errorf(
				"executing migration %s: %w",
				migration.Version,
				err,
			),
		)
	}

	// Record the migration in the same transaction.
	_, err = tx.ExecContext(
		ctx,
		`
		INSERT INTO schema_migrations (version)
		VALUES ($1)
		`,
		migration.Version,
	)

	if err != nil {
		return rollbackWithError(
			tx,
			fmt.Errorf(
				"recording migration %s: %w",
				migration.Version,
				err,
			),
		)
	}

	// Commit schema changes and migration history together.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"committing migration %s: %w",
			migration.Version,
			err,
		)
	}

	return nil
}

// rollbackWithError rolls back a failed migration transaction.
func rollbackWithError(
	tx *sql.Tx,
	cause error,
) error {
	rollbackErr := tx.Rollback()

	if rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
		return fmt.Errorf(
			"%w; rollback also failed: %v",
			cause,
			rollbackErr,
		)
	}

	return cause
}

// releaseMigrationLock releases the session-level advisory lock.
func releaseMigrationLock(conn *sql.Conn) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	var unlocked bool

	err := conn.QueryRowContext(
		ctx,
		"SELECT pg_advisory_unlock($1)",
		migrationLockID,
	).Scan(&unlocked)

	if err != nil {
		log.Printf("WARNING: could not release migration lock: %v", err)
		return
	}

	if !unlocked {
		log.Println("WARNING: migration lock was not held at unlock time.")
		return
	}

	log.Println("Migration lock released.")
}
