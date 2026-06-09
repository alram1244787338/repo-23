package repositories

import (
	"database/sql"

	"tax-review-console/src/models"
)

type ProcessRecordRepository struct {
	db *sql.DB
}

func NewProcessRecordRepository(db *sql.DB) *ProcessRecordRepository {
	return &ProcessRecordRepository{db: db}
}

func (r *ProcessRecordRepository) Create(pr *models.ProcessRecord) error {
	query := `INSERT INTO process_records (code, name, status, owner, input_list, remark, package_id)
			  VALUES ($1, $2, $3, $4, $5, $6, $7)
			  RETURNING id, created_at, updated_at`
	return r.db.QueryRow(query, pr.Code, pr.Name, pr.Status, pr.Owner, pr.InputList, pr.Remark, pr.PackageID).
		Scan(&pr.ID, &pr.CreatedAt, &pr.UpdatedAt)
}

func (r *ProcessRecordRepository) GetByID(id int) (*models.ProcessRecord, error) {
	pr := &models.ProcessRecord{}
	query := `SELECT id, code, name, status, owner, input_list, created_at, updated_at, remark, package_id
			  FROM process_records WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&pr.ID, &pr.Code, &pr.Name, &pr.Status, &pr.Owner,
		&pr.InputList, &pr.CreatedAt, &pr.UpdatedAt, &pr.Remark, &pr.PackageID)
	if err != nil {
		return nil, err
	}
	return pr, nil
}

func (r *ProcessRecordRepository) GetAll(limit, offset int) ([]models.ProcessRecord, error) {
	query := `SELECT id, code, name, status, owner, input_list, created_at, updated_at, remark, package_id
			  FROM process_records ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.ProcessRecord
	for rows.Next() {
		var pr models.ProcessRecord
		if err := rows.Scan(&pr.ID, &pr.Code, &pr.Name, &pr.Status, &pr.Owner,
			&pr.InputList, &pr.CreatedAt, &pr.UpdatedAt, &pr.Remark, &pr.PackageID); err != nil {
			return nil, err
		}
		records = append(records, pr)
	}
	return records, nil
}

func (r *ProcessRecordRepository) GetByPackageID(packageID int) ([]models.ProcessRecord, error) {
	query := `SELECT id, code, name, status, owner, input_list, created_at, updated_at, remark, package_id
			  FROM process_records WHERE package_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.ProcessRecord
	for rows.Next() {
		var pr models.ProcessRecord
		if err := rows.Scan(&pr.ID, &pr.Code, &pr.Name, &pr.Status, &pr.Owner,
			&pr.InputList, &pr.CreatedAt, &pr.UpdatedAt, &pr.Remark, &pr.PackageID); err != nil {
			return nil, err
		}
		records = append(records, pr)
	}
	return records, nil
}

func (r *ProcessRecordRepository) Update(pr *models.ProcessRecord) error {
	query := `UPDATE process_records SET name = $1, status = $2, owner = $3, input_list = $4,
			  remark = $5, package_id = $6, updated_at = CURRENT_TIMESTAMP WHERE id = $7`
	_, err := r.db.Exec(query, pr.Name, pr.Status, pr.Owner, pr.InputList, pr.Remark, pr.PackageID, pr.ID)
	return err
}

func (r *ProcessRecordRepository) Delete(id int) error {
	query := `DELETE FROM process_records WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *ProcessRecordRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM process_records`).Scan(&count)
	return count, err
}

func (r *ProcessRecordRepository) CountByStatus(status string) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM process_records WHERE status = $1`, status).Scan(&count)
	return count, err
}