package db

import (
	"database/sql"
	"fmt"
)

func DbWorker(db *sql.DB, writeChan <-chan DbQuery) {
	for query := range writeChan {
		_, err := db.Exec(query.Query, query.Args...)
		if err != nil {
			fmt.Printf("DB EXEC ERROR: %v\nQuery: %s\nArgs: %v\n", err, query.Query, query.Args)
		}
		if query.Result != nil {
			query.Result <- err
		}
	}
}
