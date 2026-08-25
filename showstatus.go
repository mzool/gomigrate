package main

import (
	"context"
	"fmt"
)

func showStatus() {
	q := `select id, filename, applied_at from migrations order by id;`

	pool := connectDB(false)
	defer pool.Close()
	rows, err := pool.Query(context.Background(), q)
	if err != nil {
		panic(err)
	}

	for rows.Next() {
		var a MigrationRecord
		if err = rows.Scan(&a.ID, &a.FileName, &a.AppliedAt); err != nil {
			panic(err)
		}
		fmt.Printf("%s- %s: applied: %s\n", a.ID, a.FileName, a.AppliedAt)
	}

}
