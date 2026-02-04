package db

import (
	"database/sql"
	"encoding/json"
	"os"
)

func ExportHistory(db *sql.DB, path string) error {
	var export HistoryExport

	rows, err := db.Query(`SELECT request, response FROM history`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var request string
		var response string

		if err := rows.Scan(&request, &response); err != nil {
			return err
		}
		export.History = append(export.History, HistoryEntry{
			Request:  []byte(request),
			Response: []byte(response),
		})
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")

	return enc.Encode(export)
}
