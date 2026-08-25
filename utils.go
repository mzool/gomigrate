package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var projectSettings settings
var currentPath string
var err error
var settingPath string

type settings struct {
	DBURL         string `json:"dburl"`
	MigrationsDir string `json:"migrations_dir"`
	SeedsDir      string `json:"seeds_dir"`
}

type MigrationRecord struct {
	ID        string    `json:"id"`
	FileName  string    `json:"filename"`
	Checksum  string    `json:"checksum"`
	AppliedAt time.Time `json:"applied_at"`
}

type MigrationFile struct {
	Name     string
	Path     string
	Checksum string
	Migrated bool
}

func connectDB(ping bool) *pgxpool.Pool {
	config, err := pgxpool.ParseConfig(projectSettings.DBURL)
	if err != nil {
		panic(err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		panic(err)
	}
	err = pool.Ping(context.Background())
	if err != nil {
		panic(err)
	}

	if ping {
		fmt.Println("Pong!")
	}
	return pool
}
func sliceToMap[T comparable](slice []T) map[T]int {
	m := make(map[T]int, len(slice))

	for i, key := range slice {
		m[key] = i + 1
	}

	return m
}

func fileChecksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()

	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func executeMigration(
	ctx context.Context,
	pool *pgxpool.Pool,
	m MigrationFile,
) error {
	// transaction
	tsx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}

	defer tsx.Rollback(ctx)

	content, err := os.ReadFile(m.Path)
	if err != nil {
		return err
	}

	_, err = tsx.Exec(ctx, string(content))
	if err != nil {
		return fmt.Errorf("execute migration %s: %w", m.Path, err)
	}

	q := `
	INSERT INTO migrations
		(filename, checksum, applied_at, version)
	VALUES
		($1, $2, $3, $4)
`

	_, err = tsx.Exec(ctx, q, m.Name, m.Checksum, time.Now(), time.Now())
	if err != nil {
		return fmt.Errorf("record migration %s: %w", m.Path, err)
	}

	if err := tsx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", m.Path, err)
	}

	return nil
}
