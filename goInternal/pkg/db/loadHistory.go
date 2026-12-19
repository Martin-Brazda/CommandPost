package db

import (
	"database/sql"
)

// HistoryLimit caps how many recent requests the sidebar loads. Export reads the full table.
const HistoryLimit = 200

func LoadHistory(db *sql.DB) ([]HistoryRecord, error) {
	rows, err := db.Query("SELECT id, request, response, timestamp FROM history ORDER BY id DESC LIMIT ?", HistoryLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := []HistoryRecord{}
	for rows.Next() {
		var record HistoryRecord
		if err := rows.Scan(&record.ID, &record.Request, &record.Response, &record.Timestamp); err != nil {
			return nil, err
		}
		history = append(history, record)
	}
	return history, rows.Err()
}
