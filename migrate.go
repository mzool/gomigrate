package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

var createMigrationTable = `CREATE TABLE IF NOT EXISTS migrations(
id SERIAL PRIMARY KEY,
filename VARCHAR(255) UNIQUE NOT NULL,
checksum text NOT NULL,
applied_at TIMESTAMPTZ DEFAULT NOW()
);`

func migrate() {
	// check if migration table exists
	var migrationTableExists bool
	tableExistsQuery := `SELECT to_regclass('public.migrations') IS NOT NULL;`
	pool := connectDB(false)
	defer pool.Close()

	err = pool.QueryRow(context.Background(), tableExistsQuery).Scan(&migrationTableExists)
	if err != nil {
		panic(err)
	}

	if !migrationTableExists {
		_, err = pool.Exec(context.Background(), createMigrationTable)
		if err != nil {
			panic(err)
		}
	}

	// get all migration files
	all, err := os.ReadDir(filepath.Join(currentPath, projectSettings.MigrationsDir))
	if err != nil {
		panic(err)
	}
	if len(all) == 0 {
		fmt.Println("no migrations files found.")
		return
	}

	// read all files, save contents and calculate checksum
	allMigrationsFiles := make(map[string]MigrationFile, len(all))
	for _, file := range all {
		p := filepath.Join(currentPath, projectSettings.MigrationsDir, file.Name())
		checksum, err := fileChecksum(p)
		if err != nil {
			panic(err)
		}
		allMigrationsFiles[file.Name()] = MigrationFile{
			Name:     file.Name(),
			Checksum: checksum,
			Path:     p,
		}

	}

	// get all the migrations in database
	rows, err := pool.Query(context.Background(), `select id, filename, checksum, applied_at from migrations order by applied_at desc;`)
	if err != nil {
		panic(err)
	}

	allDbMigrations := make(map[string]MigrationRecord)

	for rows.Next() {
		var migrationRecord MigrationRecord
		if err = rows.Scan(&migrationRecord.ID, &migrationRecord.FileName,
			&migrationRecord.Checksum, &migrationRecord.AppliedAt,
		); err != nil {
			panic(err)
		}
		allDbMigrations[migrationRecord.FileName] = migrationRecord
	}

	// check for files not migrated yet and compare checksum for it with all in db,
	for _, mig := range allMigrationsFiles {

		// if file exist in db log warning and checksum changed
		v, ok := allDbMigrations[mig.Name]
		if ok {
			if v.Checksum != mig.Checksum {
				fmt.Printf("warning: file %s is migrated on %s and changed after, dropped.\n", v.FileName, v.AppliedAt)
			}
			continue
		}
		// migrate
		err = executeMigration(context.Background(), pool, mig)
		if err != nil {
			panic(err)
		}
		fmt.Printf("Migration %s applied successfully!", mig.Name)
	}

}
