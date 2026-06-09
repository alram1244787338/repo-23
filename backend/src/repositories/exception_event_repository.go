package repositories

import (
	"database/sql"
	"time"

	"tax-review-console/src/models"
)

type ExceptionEventRepository struct {
	db *sql.DB
}

func NewExceptionEventRepository(db *sql.DB) *ExceptionEventRepository {
	return &ExceptionEventRepository{db: db}
}

func (r *ExceptionEventRepository) Create(ee *models.ExceptionEvent) error {
	query := `INSERT INTO exception_events (code, name, status, owner, exception_type, priority, caliber_description, assigned_to, remark, package_id, attachment_id)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			  RETURNING id, created_at, updated_at`
	return r.db.QueryRow(query, ee.Code, ee.Name, ee.Status, ee.Owner, ee.ExceptionType, ee.Priority,
		ee.CaliberDescription, ee.AssignedTo, ee.Remark, ee.PackageID, ee.AttachmentID).
		Scan(&ee.ID, &ee.CreatedAt, &ee.UpdatedAt)
}

func (r *ExceptionEventRepository) GetByID(id int) (*models.ExceptionEvent, error) {
	ee := &models.ExceptionEvent{}
	query := `SELECT id, code, name, status, owner, exception_type, priority, caliber_description, assigned_to,
			  closed_at, close_reason, created_at, updated_at, remark, package_id, attachment_id
			  FROM exception_events WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&ee.ID, &ee.Code, &ee.Name, &ee.Status, &ee.Owner,
		&ee.ExceptionType, &ee.Priority, &ee.CaliberDescription, &ee.AssignedTo, &ee.ClosedAt,
		&ee.CloseReason, &ee.CreatedAt, &ee.UpdatedAt, &ee.Remark, &ee.PackageID, &ee.AttachmentID)
	if err != nil {
		return nil, err
	}
	return ee, nil
}

func (r *ExceptionEventRepository) GetAll(limit, offset int) ([]models.ExceptionEvent, error) {
	query := `SELECT id, code, name, status, owner, exception_type, priority, caliber_description, assigned_to,
			  closed_at, close_reason, created_at, updated_at, remark, package_id, attachment_id
			  FROM exception_events ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.ExceptionEvent
	for rows.Next() {
		var ee models.ExceptionEvent
		if err := rows.Scan(&ee.ID, &ee.Code, &ee.Name, &ee.Status, &ee.Owner, &ee.ExceptionType,
			&ee.Priority, &ee.CaliberDescription, &ee.AssignedTo, &ee.ClosedAt, &ee.CloseReason,
			&ee.CreatedAt, &ee.UpdatedAt, &ee.Remark, &ee.PackageID, &ee.AttachmentID); err != nil {
			return nil, err
		}
		events = append(events, ee)
	}
	return events, nil
}

func (r *ExceptionEventRepository) GetOpenExceptions(limit, offset int) ([]models.ExceptionEvent, error) {
	query := `SELECT id, code, name, status, owner, exception_type, priority, caliber_description, assigned_to,
			  closed_at, close_reason, created_at, updated_at, remark, package_id, attachment_id
			  FROM exception_events WHERE status = 'open' ORDER BY priority DESC, created_at ASC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.ExceptionEvent
	for rows.Next() {
		var ee models.ExceptionEvent
		if err := rows.Scan(&ee.ID, &ee.Code, &ee.Name, &ee.Status, &ee.Owner, &ee.ExceptionType,
			&ee.Priority, &ee.CaliberDescription, &ee.AssignedTo, &ee.ClosedAt, &ee.CloseReason,
			&ee.CreatedAt, &ee.UpdatedAt, &ee.Remark, &ee.PackageID, &ee.AttachmentID); err != nil {
			return nil, err
		}
		events = append(events, ee)
	}
	return events, nil
}

func (r *ExceptionEventRepository) GetByPackageID(packageID int) ([]models.ExceptionEvent, error) {
	query := `SELECT id, code, name, status, owner, exception_type, priority, caliber_description, assigned_to,
			  closed_at, close_reason, created_at, updated_at, remark, package_id, attachment_id
			  FROM exception_events WHERE package_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.ExceptionEvent
	for rows.Next() {
		var ee models.ExceptionEvent
		if err := rows.Scan(&ee.ID, &ee.Code, &ee.Name, &ee.Status, &ee.Owner, &ee.ExceptionType,
			&ee.Priority, &ee.CaliberDescription, &ee.AssignedTo, &ee.ClosedAt, &ee.CloseReason,
			&ee.CreatedAt, &ee.UpdatedAt, &ee.Remark, &ee.PackageID, &ee.AttachmentID); err != nil {
			return nil, err
		}
		events = append(events, ee)
	}
	return events, nil
}

func (r *ExceptionEventRepository) Update(ee *models.ExceptionEvent) error {
	query := `UPDATE exception_events SET name = $1, status = $2, owner = $3, exception_type = $4, priority = $5,
			  caliber_description = $6, assigned_to = $7, remark = $8, package_id = $9, attachment_id = $10, updated_at = CURRENT_TIMESTAMP
			  WHERE id = $11`
	_, err := r.db.Exec(query, ee.Name, ee.Status, ee.Owner, ee.ExceptionType, ee.Priority,
		ee.CaliberDescription, ee.AssignedTo, ee.Remark, ee.PackageID, ee.AttachmentID, ee.ID)
	return err
}

func (r *ExceptionEventRepository) Close(id int, closeReason, closedBy string) error {
	now := time.Now()
	query := `UPDATE exception_events SET status = 'closed', close_reason = $1, closed_at = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $3`
	_, err := r.db.Exec(query, closeReason, now, id)
	return err
}

func (r *ExceptionEventRepository) Assign(id int, assignedTo string) error {
	query := `UPDATE exception_events SET assigned_to = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	_, err := r.db.Exec(query, assignedTo, id)
	return err
}

func (r *ExceptionEventRepository) Delete(id int) error {
	query := `DELETE FROM exception_events WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *ExceptionEventRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM exception_events`).Scan(&count)
	return count, err
}

func (r *ExceptionEventRepository) CountByStatus(status string) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM exception_events WHERE status = $1`, status).Scan(&count)
	return count, err
}

func (r *ExceptionEventRepository) CountByPriority(priority string) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM exception_events WHERE priority = $1 AND status = 'open'`, priority).Scan(&count)
	return count, err
}