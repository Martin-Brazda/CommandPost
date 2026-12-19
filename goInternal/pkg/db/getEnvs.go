package db

import (
	"database/sql"
	"encoding/json"
	"log"
)

func GetEnvironments(db *sql.DB) ([]Environment, error) {
	rows, err := db.Query(`SELECT id, 
		COALESCE(name, ''), 
		COALESCE(base_url, ''), 
		COALESCE(access_token, ''), 
		COALESCE(refresh_token, ''), 
		COALESCE(expires_at, ''), 
		COALESCE(auth_url, ''), 
		COALESCE(token_name, ''),
		COALESCE(token_url, ''), 
		COALESCE(client_id, ''), 
		COALESCE(client_secret, ''), 
		COALESCE(redirect_uri, ''), 
		COALESCE(scope, ''), 
		COALESCE(variables, '{}'), 
		COALESCE(created_at, CURRENT_TIMESTAMP), 
		COALESCE(last_used, CURRENT_TIMESTAMP) 
	FROM environments`)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer rows.Close()

	environments := make([]Environment, 0)
	for rows.Next() {
		var environment Environment
		var variables []byte
		if err := rows.Scan(
			&environment.ID,
			&environment.Name,
			&environment.BaseURL,
			&environment.AccessToken,
			&environment.RefreshToken,
			&environment.ExpiresAt,
			&environment.AuthURL,
			&environment.TokenName,
			&environment.TokenURL,
			&environment.ClientID,
			&environment.ClientSecret,
			&environment.RedirectURI,
			&environment.Scope,
			&variables,
			&environment.CreatedAt,
			&environment.LastUsed,
		); err != nil {
			log.Println(err)
			continue
		}
		if err := json.Unmarshal(variables, &environment.Variables); err != nil {
			log.Println(err)
			continue
		}
		environments = append(environments, environment)
	}

	return environments, nil
}
