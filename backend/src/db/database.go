package db

import (
	"database/sql"
	"fmt"

	"tax-review-console/src/config"

	_ "github.com/lib/pq"
)

type Database struct {
	config *config.Config
	db     *sql.DB
}

func New(cfg *config.Config) *Database {
	return &Database{config: cfg}
}

func (d *Database) Connect() error {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		d.config.DBHost,
		d.config.DBPort,
		d.config.DBUser,
		d.config.DBPassword,
		d.config.DBName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	d.db = db
	return nil
}

func (d *Database) GetDB() *sql.DB {
	return d.db
}

func (d *Database) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

func (d *Database) Migrate() error {
	if err := d.Connect(); err != nil {
		return err
	}
	defer d.Close()

	migrations := []string{
		`CREATE TABLE IF NOT EXISTS declaration_packages (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'draft',
			owner VARCHAR(100) NOT NULL,
			tax_period VARCHAR(20) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS invoice_summaries (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			owner VARCHAR(100) NOT NULL,
			output_summary DECIMAL(15,2) DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT,
			package_id INTEGER REFERENCES declaration_packages(id)
		)`,
		`CREATE TABLE IF NOT EXISTS tax_periods (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'active',
			owner VARCHAR(100) NOT NULL,
			input_list TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS caliber_descriptions (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'draft',
			owner VARCHAR(100) NOT NULL,
			description TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS discrepancy_lists (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'open',
			owner VARCHAR(100) NOT NULL,
			attachment_package TEXT,
			risk_score DECIMAL(5,2),
			risk_explanation TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT,
			package_id INTEGER REFERENCES declaration_packages(id)
		)`,
		`CREATE TABLE IF NOT EXISTS attachments (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			owner VARCHAR(100) NOT NULL,
			tax_period VARCHAR(20) NOT NULL,
			file_path VARCHAR(500),
			file_size INTEGER,
			is_missing BOOLEAN DEFAULT FALSE,
			missing_days INTEGER DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT,
			package_id INTEGER REFERENCES declaration_packages(id)
		)`,
		`CREATE TABLE IF NOT EXISTS submission_records (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			owner VARCHAR(100) NOT NULL,
			output_summary TEXT,
			submitted_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT,
			package_id INTEGER REFERENCES declaration_packages(id)
		)`,
		`CREATE TABLE IF NOT EXISTS process_records (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'pending',
			owner VARCHAR(100) NOT NULL,
			input_list TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT,
			package_id INTEGER REFERENCES declaration_packages(id)
		)`,
		`CREATE TABLE IF NOT EXISTS exception_events (
			id SERIAL PRIMARY KEY,
			code VARCHAR(50) NOT NULL UNIQUE,
			name VARCHAR(200) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'open',
			owner VARCHAR(100) NOT NULL,
			exception_type VARCHAR(50) NOT NULL,
			priority VARCHAR(20) NOT NULL DEFAULT 'medium',
			caliber_description TEXT,
			assigned_to VARCHAR(100),
			closed_at TIMESTAMP WITH TIME ZONE,
			close_reason TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			remark TEXT,
			package_id INTEGER REFERENCES declaration_packages(id),
			attachment_id INTEGER REFERENCES attachments(id)
		)`,
		`CREATE TABLE IF NOT EXISTS configs (
			id SERIAL PRIMARY KEY,
			key VARCHAR(100) NOT NULL UNIQUE,
			value TEXT NOT NULL,
			description TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS timeline_events (
			id SERIAL PRIMARY KEY,
			entity_type VARCHAR(50) NOT NULL,
			entity_id INTEGER NOT NULL,
			event_type VARCHAR(50) NOT NULL,
			event_description TEXT,
			old_status VARCHAR(50),
			new_status VARCHAR(50),
			operator VARCHAR(100),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_declaration_packages_status ON declaration_packages(status)`,
		`CREATE INDEX IF NOT EXISTS idx_declaration_packages_tax_period ON declaration_packages(tax_period)`,
		`CREATE INDEX IF NOT EXISTS idx_invoice_summaries_package ON invoice_summaries(package_id)`,
		`CREATE INDEX IF NOT EXISTS idx_attachments_package ON attachments(package_id)`,
		`CREATE INDEX IF NOT EXISTS idx_attachments_missing ON attachments(is_missing, missing_days)`,
		`CREATE INDEX IF NOT EXISTS idx_discrepancy_lists_package ON discrepancy_lists(package_id)`,
		`CREATE INDEX IF NOT EXISTS idx_exception_events_status ON exception_events(status)`,
		`CREATE INDEX IF NOT EXISTS idx_exception_events_priority ON exception_events(priority)`,
		`CREATE INDEX IF NOT EXISTS idx_timeline_events_entity ON timeline_events(entity_type, entity_id)`,
	}

	for _, migration := range migrations {
		if _, err := d.db.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}