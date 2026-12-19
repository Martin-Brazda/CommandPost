package main

import (
	"CommandPost/goInternal/pkg/db"
	"CommandPost/goInternal/pkg/generator"
	pkg "CommandPost/goInternal/pkg/inAppExec"
	"CommandPost/goInternal/pkg/oauth"
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"

	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	_ "modernc.org/sqlite"
)

// App struct
type App struct {
	ctx    context.Context
	db     *sql.DB
	dbChan chan db.DbQuery
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	path, err := dbPath()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Using database %s", path)
	database, err := sql.Open("sqlite", path)
	if err != nil {
		log.Fatal(err)
	}
	a.db = database

	a.db.Exec("PRAGMA journal_mode=WAL;")
	a.db.Exec("PRAGMA busy_timeout=5000;")
	a.db.SetMaxOpenConns(1)

	a.dbChan = make(chan db.DbQuery, 100)
	go db.DbWorker(a.db, a.dbChan)
	db.CreateCollectionsTable(a.db)
	db.CreateHistoryTable(a.db)
	db.CreateEnvironmentsTable(a.db)
}

// dbPath picks where the SQLite file lives:
//  1. $COMMANDPOST_DB if set
//  2. ./commandpost.db if it already exists (keeps existing dev data working)
//  3. <user config dir>/CommandPost/commandpost.db, so packaged builds don't depend on
//     the working directory they were launched from.
func dbPath() (string, error) {
	if p := os.Getenv("COMMANDPOST_DB"); p != "" {
		return p, nil
	}
	const legacy = "commandpost.db"
	if _, err := os.Stat(legacy); err == nil {
		return legacy, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return legacy, nil
	}
	dir = filepath.Join(dir, "CommandPost")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create data dir: %w", err)
	}
	return filepath.Join(dir, "commandpost.db"), nil
}

func (a *App) SelectDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Output Directory",
	})
}

func (a *App) SelectFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select File",
	})
}

func (a *App) SaveFileDialog(title string, defaultFilename string, filters []runtime.FileFilter) (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: defaultFilename,
		Filters:         filters,
	})
}

func (a *App) ValidateSpec(path string) (bool, error) {
	loader := openapi3.NewLoader()
	var err error
	if isURL(path) {
		u, _ := url.Parse(path)
		_, err = loader.LoadFromURI(u)
	} else {
		_, err = loader.LoadFromFile(path)
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (a *App) GetAuthInfo(path string) ([]generator.AuthScheme, error) {
	loader := openapi3.NewLoader()
	var doc *openapi3.T
	var err error
	if isURL(path) {
		u, _ := url.Parse(path)
		doc, err = loader.LoadFromURI(u)
	} else {
		doc, err = loader.LoadFromFile(path)
	}
	if err != nil {
		return nil, err
	}

	schemesMap := generator.DetectAuth(doc)
	schemes := make([]generator.AuthScheme, 0, len(schemesMap))
	for _, s := range schemesMap {
		schemes = append(schemes, s)
	}
	return schemes, nil
}

func (a *App) Generate(specPath, outputDir, moduleName string) error {
	gen := generator.NewGenerator()

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	return gen.Generate(specPath, outputDir, moduleName)
}

func isURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme != "" && u.Host != ""
}

func (a *App) ParseSpecDetails(path string) (pkg.SpecDetails, error) {
	specs, err := pkg.ParseSpec(path)
	if err != nil {
		return pkg.SpecDetails{}, err
	}
	return specs, nil
}

func (a *App) ExecuteRequest(req pkg.RequestData) (pkg.ResponseData, error) {
	response, err := pkg.ExecuteHTTP(req)
	if err != nil {
		return pkg.ResponseData{}, err
	}
	return response, nil
}

func (a *App) ImportCollections(path string) (*db.PostmanCollection, error) {
	return db.ImportCollections(a.dbChan, path)
}
func (a *App) ExportCollection(name string, path string) error {
	return db.ExportCollection(a.db, name, path)
}

func (a *App) SaveCollection(name string, requests []pkg.RequestData) error {
	return db.SaveCollection(a.dbChan, name, requests)
}

func (a *App) LoadCollection() ([]db.Collection, error) {
	collections, err := db.LoadCollections(a.db)
	if err != nil {
		return nil, err
	}
	return collections, nil
}

func (a *App) DeleteCollection(name string) error {
	return db.DeleteCollection(a.dbChan, name)
}

func (a *App) SaveHistory(req pkg.RequestData, res pkg.ResponseData) error {
	return db.SaveHistory(a.dbChan, req, res)
}

func (a *App) DeleteHistoryItem(id int) error {
	return db.DeleteHistoryItem(a.dbChan, id)
}

func (a *App) LoadHistory() ([]db.HistoryRecord, error) {
	history, err := db.LoadHistory(a.db)
	if err != nil {
		return nil, err
	}
	return history, nil
}

func (a *App) GetEnvironments() ([]db.Environment, error) {
	environments, err := db.GetEnvironments(a.db)
	if err != nil {
		return nil, err
	}
	return environments, nil
}

func (a *App) SaveEnvironment(env db.Environment) (db.Environment, error) {
	return db.SaveEnvironment(a.db, a.dbChan, env)
}

func (a *App) DeleteEnvironment(name string) error {
	return db.DeleteEnvironment(a.dbChan, name)
}

func (a *App) UploadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (a *App) DeleteHistory() error {
	return db.DeleteHistory(a.dbChan)
}

func (a *App) ExportHistory(path string) error {
	return db.ExportHistory(a.db, path)
}

func (a *App) PerformOAuthFlow(env db.Environment) (db.Environment, error) {
	// Use environment variables or direct config
	// The environment's own Scope field wins; a "scope" variable is the older fallback.
	scope := env.Scope
	if scope == "" {
		scope = env.Variables["scope"]
	}
	if scope == "" {
		scope = "openid profile email"
	}

	accessToken, refreshToken, expiresIn, err := oauth.PerformOAuthFlow(oauth.FlowConfig{
		ClientID:      env.ClientID,
		ClientSecret:  env.ClientSecret,
		TokenEndpoint: env.TokenURL,
		AuthEndpoint:  env.AuthURL,
		RedirectURI:   env.RedirectURI,
		Scope:         scope,
	}, func(url string) {
		runtime.BrowserOpenURL(a.ctx, url)
	})

	if err != nil {
		return env, err
	}

	updatedEnv := env
	updatedEnv.AccessToken = accessToken
	updatedEnv.RefreshToken = refreshToken

	if expiresIn > 0 {
		expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
		updatedEnv.ExpiresAt = expiry.Format(time.RFC3339)
	}

	finalEnv, err := a.SaveEnvironment(updatedEnv)
	if err != nil {
		return updatedEnv, fmt.Errorf("failed to save tokens: %w", err)
	}

	return finalEnv, nil
}
