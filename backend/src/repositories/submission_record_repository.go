package repositories

import (
	"database/sql"

	"tax-review-console/src/models"
)

type SubmissionRecordRepository struct {
	db *sql.DB
}

func NewSubmissionRecordRepository(db *sql.DB) *SubmissionRecordRepository {
	return &SubmissionRecordRepository{db: db}
}

func (r *SubmissionRecordRepository) Create(sr *models.SubmissionRecord) error {
	query := `INSERT INTO submission_records (code, name, status, owner, output_summary, submitted_at, remark, package_id)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			  RETURNING id, created_at, updated_at`
	return r.db.QueryRow(query, sr.Code, sr.Name, sr.Status, sr.Owner, sr.OutputSummary, sr.SubmittedAt, sr.Remark, sr.PackageID).
		Scan(&sr.ID, &sr.CreatedAt, &sr.UpdatedAt)
}

func (r *SubmissionRecordRepository) GetByID(id int) (*models.SubmissionRecord, error) {
	sr := &models.SubmissionRecord{}
	query := `SELECT id, code, name, status, owner, output_summary, submitted_at, created_at, updated_at, remark, package_id
			  FROM submission_records WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&sr.ID, &sr.Code, &sr.Name, &sr.Status, &sr.Owner,
		&sr.OutputSummary, &sr.SubmittedAt, &sr.CreatedAt, &sr.UpdatedAt, &sr.Remark, &sr.PackageID)
	if err != nil {
		return nil, err
	}
	return sr, nil
}

func (r *SubmissionRecordRepository) GetAll(limit, offset int) ([]models.SubmissionRecord, error) {
	query := `SELECT id, code, name, status, owner, output_summary, submitted_at, created_at, updated_at, remark, package_id
			  FROM submission_records ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.SubmissionRecord
	for rows.Next() {
		var sr models.SubmissionRecord
		if err := rows.Scan(&sr.ID, &sr.Code, &sr.Name, &sr.Status, &sr.Owner,
			&sr.OutputSummary, &sr.SubmittedAt, &sr.CreatedAt, &sr.UpdatedAt, &sr.Remark, &sr.PackageID); err != nil {
			return nil, err
		}
		records = append(records, sr)
	}
	return records, nil
}

func (r *SubmissionRecordRepository) GetByPackageID(packageID int) ([]models.SubmissionRecord, error) {
	query := `SELECT id, code, name, status, owner, output_summary, submitted_at, created_at, updated_at, remark, package_id
			  FROM submission_records WHERE package_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.SubmissionRecord
	for rows.Next() {
		var sr models.SubmissionRecord
		if err := rows.Scan(&sr.ID, &sr.Code, &sr.Name, &sr.Status, &sr.Owner,
			&sr.OutputSummary, &sr.SubmittedAt, &sr.CreatedAt, &sr.UpdatedAt, &sr.Remark, &sr.PackageID); err != nil {
			return nil, err
		}
		records = append(records, sr)
	}
	return records, nil
}

func (r *SubmissionRecordRepository) Update(sr *models.SubmissionRecord) error {
	query := `UPDATE submission_records SET name = $1, status = $2, owner = $3, output_summary = $4,
			  submitted_at = $5, remark = $6, package_id = $7, updated_at = CURRENT_TIMESTAMP WHERE id = $8`
	_, err := r.db.Exec(query, sr.Name, sr.Status, sr.Owner, sr.OutputSummary, sr.SubmittedAt, sr.Remark, sr.PackageID, sr.ID)
	return err
}

func (r *SubmissionRecordRepository) Delete(id int) error {
	query := `DELETE FROM submission_records WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *SubmissionRecordRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM submission_records`).Scan(&count)
	return count, err
}

func (r *SubmissionRecordRepository) CountByStatus(status string) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM submission_records WHERE status = $1`, status).Scan(&count)
	return count, err
}