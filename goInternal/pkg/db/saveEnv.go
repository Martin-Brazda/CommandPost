package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

func SaveEnvironment(db *sql.DB, dbChan chan<- DbQuery, env Environment) (Environment, error) {
	data, err := json.Marshal(env.Variables)
	if err != nil {
		return env, err
	}
	result := make(chan error, 1)
	var id any = env.ID
	if env.ID == 0 {
		id = nil
	}

	dbChan <- DbQuery{
		Query: `INSERT OR REPLACE INTO environments (id, name, base_url, access_token, refresh_token, expires_at, 
		auth_url, token_url, client_id, client_secret, redirect_uri, scope, variables, created_at, last_used)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		Args: []any{
			id, env.Name, env.BaseURL, env.AccessToken, env.RefreshToken, env.ExpiresAt,
			env.AuthURL, env.TokenURL, env.ClientID, env.ClientSecret, env.RedirectURI, env.Scope,
			string(data), env.CreatedAt, env.LastUsed,
		},
		Result: result,
	}

	if err := <-result; err != nil {
		return env, err
	}

	// Fetch the saved environment back to get the ID if it was new
	envs, err := GetEnvironments(db)
	if err != nil {
		return env, nil // Fallback to original if fetch fails
	}

	for _, e := range envs {
		if e.Name == env.Name {
			return e, nil
		}
	}

	return env, fmt.Errorf("could not find saved environment with name %s", env.Name)
}
