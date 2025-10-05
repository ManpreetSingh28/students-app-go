package sqlite

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(dbPath string, migrationsDir string) error {
	m, err := migrate.New(
		fmt.Sprintf("file://%s", migrationsDir),
		fmt.Sprintf("sqlite://%s", dbPath),
	)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	log.Println("Migrations applied successfully")
	return nil
}

func EnsureMigrations(migrationsDir string) error {
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		if err := os.Mkdir(migrationsDir, 0755); err != nil {
			return fmt.Errorf("failed to create migrations dir: %w", err)
		}
	}

	upPath := filepath.Join(migrationsDir, "001_create_students_table.up.sql")
	downPath := filepath.Join(migrationsDir, "001_create_students_table.down.sql")

	if _, err := os.Stat(upPath); os.IsNotExist(err) {
		upContent := `CREATE TABLE students (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    age INTEGER NOT NULL
);`
		if err := os.WriteFile(upPath, []byte(upContent), 0644); err != nil {
			return fmt.Errorf("failed to write up migration: %w", err)
		}
	}

	if _, err := os.Stat(downPath); os.IsNotExist(err) {
		downContent := `DROP TABLE IF EXISTS students;`
		if err := os.WriteFile(downPath, []byte(downContent), 0644); err != nil {
			return fmt.Errorf("failed to write down migration: %w", err)
		}
	}

	return nil
}
