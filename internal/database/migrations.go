package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"test_api/internal/helpers"

	_ "github.com/lib/pq"
)

// Проверяем версию миграций и логирует предупреждение, если используется не последняя версия
func CheckMigrations() error {
	migrationsDir := helpers.GetEnv("MIGRATIONS_DIR", "/app/migrations")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		helpers.GetEnv("DB_HOST", "localhost"),
		helpers.GetEnv("DB_USER", "postgres"),
		helpers.GetEnv("DB_PASSWORD", "postgres"),
		helpers.GetEnv("DB_NAME", "chats_db"),
		helpers.GetEnv("DB_PORT", "5432"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к базе данных для проверки миграций: %w", err)
	}
	defer db.Close()

	var currentVersion int64
	err = db.QueryRow("SELECT version_id FROM goose_db_version ORDER BY id DESC LIMIT 1").Scan(&currentVersion)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Println("Нет миграций в базе данных")
			return nil
		}
		return fmt.Errorf("failed to get current migration version: %w", err)
	}

	// Получаем список всех миграций
	migrations, err := getMigrationFiles(migrationsDir)
	if err != nil {
		log.Printf("Warning: failed to read migration files: %v", err)
		return nil
	}

	if len(migrations) == 0 {
		log.Println("Warning: No migration files found")
		return nil
	}

	// Находим последнюю миграцию
	lastMigration := migrations[len(migrations)-1]
	lastVersion, err := extractVersionFromFilename(lastMigration)
	if err != nil {
		log.Printf("Warning: failed to extract version from migration file: %v", err)
		return nil
	}

	// Проверяем, является ли текущая версия миграции последней
	if currentVersion < lastVersion {
		log.Printf("WARNING: Database is not using the latest migration version!")
		log.Printf("Current version: %d, Latest version: %d", currentVersion, lastVersion)
		log.Printf("Please run migrations to update the database")
	} else if currentVersion == lastVersion {
		log.Printf("Database is up to date. Current migration version: %d", currentVersion)
	} else {
		log.Printf("Database version (%d) is newer than migration files. This should not happen.", currentVersion)
	}

	return nil
}

// Получает список файлов миграций
func getMigrationFiles(dir string) ([]string, error) {
	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".sql") {
			files = append(files, info.Name())
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

// Извлекает версию из имени файла миграции (формат: YYYYMMDDHHMMSS_description.sql)
func extractVersionFromFilename(filename string) (int64, error) {
	parts := strings.Split(filename, "_")
	if len(parts) == 0 {
		return 0, fmt.Errorf("invalid migration filename format: %s", filename)
	}

	versionStr := parts[0]
	version, err := strconv.ParseInt(versionStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse version from filename %s: %w", filename, err)
	}

	return version, nil
}
