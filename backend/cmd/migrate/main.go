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

	// Unique PostgreSQL advisory lock ID for ProjectSphere migrations.
	migrationLockID int64 = 8675309

	migrationTimeout = 10 * time.Minute
)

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

	// 2. Load and validate migration files before connecting.
	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("loading migrations: %w", err)
	}

	log.Printf("Found %d migration file(s).", len(migrations))

	// 3. Establish the database connection.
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

	// Pin one connection for the advisory lock and migrations.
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

	// 5. Acquire a non-blocking advisory lock.
	// This prevents another migration process from running concurrently.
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

	// Release the session-level lock before closing the connection.
	defer releaseMigrationLock(conn)

	log.Println("Migration lock acquired.")

	// 6. Create the migration history table.
	_, err = conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)

	if err != nil {
		return fmt.Errorf("creating schema_migrations table: %w", err)
	}

	// 7. Apply migrations in alphabetical order.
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

// isMigrationApplied checks the migration history table.
func isMigrationApplied(
	ctx context.Context,
	conn *sql.Conn,
	version string,
) (bool, error) {
	var applied bool

	err := conn.QueryRowContext(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM schema_migrations
			WHERE version = $1
		)`,
		version,
	).Scan(&applied)

	if err != nil {
		return false, err
	}

	return applied, nil
}

// applyMigration executes one migration and records it
// in the same transaction.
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

	// Execute migration SQL.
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
		`INSERT INTO schema_migrations (version)
		 VALUES ($1)`,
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

	// Commit both the schema changes and migration record.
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

// releaseMigrationLock releases the advisory lock using
// a separate context so a cancelled migration can still unlock.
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
