package repositories

import (
	"database/sql"

	"tax-review-console/src/models"
)

type ConfigRepository struct {
	db *sql.DB
}

func NewConfigRepository(db *sql.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

func (r *ConfigRepository) GetByKey(key string) (*models.Config, error) {
	config := &models.Config{}
	query := `SELECT id, key, value, description, created_at, updated_at FROM configs WHERE key = $1`
	err := r.db.QueryRow(query, key).Scan(&config.ID, &config.Key, &config.Value, &config.Description,
		&config.CreatedAt, &config.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return config, nil
}

func (r *ConfigRepository) GetAll() ([]models.Config, error) {
	query := `SELECT id, key, value, description, created_at, updated_at FROM configs ORDER BY key`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []models.Config
	for rows.Next() {
		var config models.Config
		if err := rows.Scan(&config.ID, &config.Key, &config.Value, &config.Description,
			&config.CreatedAt, &config.UpdatedAt); err != nil {
			return nil, err
		}
		configs = append(configs, config)
	}
	return configs, nil
}

func (r *ConfigRepository) Upsert(config *models.Config) error {
	query := `INSERT INTO configs (key, value, description) VALUES ($1, $2, $3)
			  ON CONFLICT (key) DO UPDATE SET value = $2, description = $3, updated_at = CURRENT_TIMESTAMP
			  RETURNING id, created_at, updated_at`
	return r.db.QueryRow(query, config.Key, config.Value, config.Description).
		Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)
}

func (r *ConfigRepository) Delete(key string) error {
	query := `DELETE FROM configs WHERE key = $1`
	_, err := r.db.Exec(query, key)
	return err
}

type TimelineEventRepository struct {
	db *sql.DB
}

func NewTimelineEventRepository(db *sql.DB) *TimelineEventRepository {
	return &TimelineEventRepository{db: db}
}

func (r *TimelineEventRepository) Create(event *models.TimelineEvent) error {
	query := `INSERT INTO timeline_events (entity_type, entity_id, event_type, event_description, old_status, new_status, operator)
			  VALUES ($1, $2, $3, $4, $5, $6, $7)
			  RETURNING id, created_at`
	return r.db.QueryRow(query, event.EntityType, event.EntityID, event.EventType, event.EventDescription,
		event.OldStatus, event.NewStatus, event.Operator).Scan(&event.ID, &event.CreatedAt)
}

func (r *TimelineEventRepository) GetByEntity(entityType string, entityID int) ([]models.TimelineEvent, error) {
	query := `SELECT id, entity_type, entity_id, event_type, event_description, old_status, new_status, operator, created_at
			  FROM timeline_events WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.TimelineEvent
	for rows.Next() {
		var event models.TimelineEvent
		if err := rows.Scan(&event.ID, &event.EntityType, &event.EntityID, &event.EventType,
			&event.EventDescription, &event.OldStatus, &event.NewStatus, &event.Operator, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (r *TimelineEventRepository) GetAll(limit, offset int) ([]models.TimelineEvent, error) {
	query := `SELECT id, entity_type, entity_id, event_type, event_description, old_status, new_status, operator, created_at
			  FROM timeline_events ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.TimelineEvent
	for rows.Next() {
		var event models.TimelineEvent
		if err := rows.Scan(&event.ID, &event.EntityType, &event.EntityID, &event.EventType,
			&event.EventDescription, &event.OldStatus, &event.NewStatus, &event.Operator, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}