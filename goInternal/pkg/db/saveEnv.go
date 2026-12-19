package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
)

func SaveEnvironment(db *sql.DB, dbChan chan<- DbQuery, env Environment) (Environment, error) {
	data, err := json.Marshal(env.Variables)
	if err != nil {
		return env, err
	}
	result := make(chan error, 1)

	envs, err := GetEnvironments(db)
	if err != nil {
		return env, err
	}

	if env.ID == 0 {
		log.Println("Creating new environment")

		// Handle naming collision
		originalName := env.Name
		nameExists := true
		counter := 0
		for nameExists {
			nameExists = false
			currentName := env.Name
			if counter > 0 {
				currentName = fmt.Sprintf("%s (%d)", originalName, counter)
			}
			for _, e := range envs {
				if e.Name == currentName {
					nameExists = true
					counter++
					env.Name = currentName // Tentative name update
					break
				}
			}
			if !nameExists && counter > 0 {
				env.Name = currentName
			}
		}

		dbChan <- DbQuery{
			Query: `INSERT INTO environments (name, base_url, access_token, refresh_token, expires_at, 
			auth_url, token_name, token_url, client_id, client_secret, redirect_uri, scope, variables, created_at, last_used)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			Args: []any{
				env.Name, env.BaseURL, env.AccessToken, env.RefreshToken, env.ExpiresAt,
				env.AuthURL, env.TokenName, env.TokenURL, env.ClientID, env.ClientSecret, env.RedirectURI, env.Scope,
				string(data), env.CreatedAt, env.LastUsed,
			},
			Result: result,
		}
	} else {
		log.Println("Updating environment:", env.ID)
		dbChan <- DbQuery{
			Query: `UPDATE environments SET name=?, base_url=?, access_token=?, refresh_token=?, expires_at=?, 
			auth_url=?, token_name=?, token_url=?, client_id=?, client_secret=?, redirect_uri=?, scope=?, variables=?, last_used=?
			WHERE id = ?`,
			Args: []any{
				env.Name, env.BaseURL, env.AccessToken, env.RefreshToken, env.ExpiresAt,
				env.AuthURL, env.TokenName, env.TokenURL, env.ClientID, env.ClientSecret, env.RedirectURI, env.Scope,
				string(data), env.LastUsed, env.ID,
			},
			Result: result,
		}
	}

	if err := <-result; err != nil {
		log.Println("DB ERROR:", err)
		return env, err
	}

	// Fetch the saved environment back to get the ID if it was new or verify update
	updatedEnvs, err := GetEnvironments(db)
	if err != nil {
		return env, nil // Fallback to original if fetch fails
	}

	for _, e := range updatedEnvs {
		if e.Name == env.Name {
			return e, nil
		}
	}

	return env, fmt.Errorf("could not find saved environment with name %s", env.Name)
}
