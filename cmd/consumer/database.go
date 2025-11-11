package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"maximal/transaction-management/internal/fail"
)

var database *sql.DB

func connectDatabase() {
	connStr := fmt.Sprintf(
		"host='%s' port=%d user='%s' password='%s' dbname='%s' sslmode=disable",
		config.Database.Host,
		config.Database.Port,
		config.Database.Username,
		config.Database.Password,
		config.Database.Database,
	)
	var err error
	database, err = sql.Open("postgres", connStr)
	fail.FailOnError(err, "Cannot connect to database")
}

func closeDatabase() {
	database.Close()
}
