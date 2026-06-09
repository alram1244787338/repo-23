package repositories

import (
	"database/sql"

	"tax-review-console/src/models"
)

type DiscrepancyListRepository struct {
	db *sql.DB
}

func NewDiscrepancyListRepository(db *sql.DB) *DiscrepancyListRepository {
	return &DiscrepancyListRepository{db: db}
}

func (r *DiscrepancyListRepository) Create(dl *models.DiscrepancyList) error {
	query := `INSERT INTO discrepancy_lists (code, name, status, owner, attachment_package, remark, package_id)
			  VALUES ($1, $2, $3, $4, $5, $6, $7)
			  RETURNING id, created_at, updated_at`
	return r.db.QueryRow(query, dl.Code, dl.Name, dl.Status, dl.Owner, dl.AttachmentPackage, dl.Remark, dl.PackageID).
		Scan(&dl.ID, &dl.CreatedAt, &dl.UpdatedAt)
}

func (r *DiscrepancyListRepository) GetByID(id int) (*models.DiscrepancyList, error) {
	dl := &models.DiscrepancyList{}
	query := `SELECT id, code, name, status, owner, attachment_package, risk_score, risk_explanation,
			  created_at, updated_at, remark, package_id
			  FROM discrepancy_lists WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&dl.ID, &dl.Code, &dl.Name, &dl.Status, &dl.Owner,
		&dl.AttachmentPackage, &dl.RiskScore, &dl.RiskExplanation, &dl.CreatedAt, &dl.UpdatedAt,
		&dl.Remark, &dl.PackageID)
	if err != nil {
		return nil, err
	}
	return dl, nil
}

func (r *DiscrepancyListRepository) GetAll(limit, offset int) ([]models.DiscrepancyList, error) {
	query := `SELECT id, code, name, status, owner, attachment_package, risk_score, risk_explanation,
			  created_at, updated_at, remark, package_id
			  FROM discrepancy_lists ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var discrepancies []models.DiscrepancyList
	for rows.Next() {
		var dl models.DiscrepancyList
		if err := rows.Scan(&dl.ID, &dl.Code, &dl.Name, &dl.Status, &dl.Owner,
			&dl.AttachmentPackage, &dl.RiskScore, &dl.RiskExplanation, &dl.CreatedAt, &dl.UpdatedAt,
			&dl.Remark, &dl.PackageID); err != nil {
			return nil, err
		}
		discrepancies = append(discrepancies, dl)
	}
	return discrepancies, nil
}

func (r *DiscrepancyListRepository) GetByPackageID(packageID int) ([]models.DiscrepancyList, error) {
	query := `SELECT id, code, name, status, owner, attachment_package, risk_score, risk_explanation,
			  created_at, updated_at, remark, package_id
			  FROM discrepancy_lists WHERE package_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var discrepancies []models.DiscrepancyList
	for rows.Next() {
		var dl models.DiscrepancyList
		if err := rows.Scan(&dl.ID, &dl.Code, &dl.Name, &dl.Status, &dl.Owner,
			&dl.AttachmentPackage, &dl.RiskScore, &dl.RiskExplanation, &dl.CreatedAt, &dl.UpdatedAt,
			&dl.Remark, &dl.PackageID); err != nil {
			return nil, err
		}
		discrepancies = append(discrepancies, dl)
	}
	return discrepancies, nil
}

func (r *DiscrepancyListRepository) Update(dl *models.DiscrepancyList) error {
	query := `UPDATE discrepancy_lists SET name = $1, status = $2, owner = $3, attachment_package = $4,
			  risk_score = $5, risk_explanation = $6, remark = $7, package_id = $8, updated_at = CURRENT_TIMESTAMP
			  WHERE id = $9`
	_, err := r.db.Exec(query, dl.Name, dl.Status, dl.Owner, dl.AttachmentPackage, dl.RiskScore,
		dl.RiskExplanation, dl.Remark, dl.PackageID, dl.ID)
	return err
}

func (r *DiscrepancyListRepository) UpdateRiskScore(id int, riskScore float64, explanation string) error {
	query := `UPDATE discrepancy_lists SET risk_score = $1, risk_explanation = $2, updated_at = CURRENT_TIMESTAMP
			  WHERE id = $3`
	_, err := r.db.Exec(query, riskScore, explanation, id)
	return err
}

func (r *DiscrepancyListRepository) UpdateStatus(id int, status string) error {
	query := `UPDATE discrepancy_lists SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *DiscrepancyListRepository) Delete(id int) error {
	query := `DELETE FROM discrepancy_lists WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *DiscrepancyListRepository) Count() (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM discrepancy_lists`).Scan(&count)
	return count, err
}

func (r *DiscrepancyListRepository) CountByStatus(status string) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM discrepancy_lists WHERE status = $1`, status).Scan(&count)
	return count, err
}