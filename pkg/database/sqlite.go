package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

type Config struct {
	Path string
}

func Init(cfg Config) error {
	var err error

	// Ensure database directory exists
	dir := filepath.Dir(cfg.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	DB, err = sql.Open("sqlite3", cfg.Path)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("Database connected: %s", cfg.Path)

	if err := createTables(); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

func createTables() error {
	queries := []string{
		// KV Table
		`CREATE TABLE IF NOT EXISTS kv (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			key TEXT UNIQUE NOT NULL,
			value TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_kv_key ON kv(key)`,

		// Trigger Rule Table
		`CREATE TABLE IF NOT EXISTS trigger_rule (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			enabled BOOLEAN DEFAULT 1,
			camera_dids TEXT NOT NULL,
			condition TEXT NOT NULL,
			execute_info TEXT,
			filter TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_trigger_rule_name ON trigger_rule(name)`,
		`CREATE INDEX IF NOT EXISTS idx_trigger_rule_enabled ON trigger_rule(enabled)`,

		// Model Vendor Table
		`CREATE TABLE IF NOT EXISTS model_vendor (
			id TEXT PRIMARY KEY,
			base_url TEXT NOT NULL,
			api_key TEXT NOT NULL,
			model_name TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_model_vendor_model_name ON model_vendor(model_name)`,
		`CREATE INDEX IF NOT EXISTS idx_model_vendor_base_url ON model_vendor(base_url)`,

		// MCP Config Table
		`CREATE TABLE IF NOT EXISTS mcp_config (
			id TEXT PRIMARY KEY,
			access_type TEXT NOT NULL,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			provider TEXT DEFAULT '',
			provider_website TEXT DEFAULT '',
			timeout INTEGER DEFAULT 60,
			enable BOOLEAN DEFAULT 1,
			url TEXT,
			request_header_token TEXT,
			command TEXT,
			args TEXT,
			env_vars TEXT,
			working_directory TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_mcp_config_name ON mcp_config(name)`,
		`CREATE INDEX IF NOT EXISTS idx_mcp_config_access_type ON mcp_config(access_type)`,
		`CREATE INDEX IF NOT EXISTS idx_mcp_config_provider ON mcp_config(provider)`,

		// Chat History Table
		`CREATE TABLE IF NOT EXISTS chat_history (
			session_id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			timestamp INTEGER NOT NULL,
			messages TEXT,
			session TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_chat_history_title ON chat_history(title)`,
		`CREATE INDEX IF NOT EXISTS idx_chat_history_created_at ON chat_history(created_at)`,

		// Trigger Rule Log Table
		`CREATE TABLE IF NOT EXISTS trigger_rule_log (
			id TEXT PRIMARY KEY,
			timestamp INTEGER NOT NULL,
			trigger_rule_id TEXT NOT NULL,
			trigger_rule_name TEXT NOT NULL,
			trigger_rule_condition TEXT NOT NULL,
			camera_condition_results TEXT NOT NULL,
			execute_result TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_trigger_rule_log_timestamp ON trigger_rule_log(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_trigger_rule_log_rule_id ON trigger_rule_log(trigger_rule_id)`,
		`CREATE INDEX IF NOT EXISTS idx_trigger_rule_log_created_at ON trigger_rule_log(created_at)`,
	}

	for _, query := range queries {
		if _, err := DB.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query: %s, error: %w", query, err)
		}
	}

	return nil
}
