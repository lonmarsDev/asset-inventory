package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/sethdev/asset-inventory/internal/models"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListEmployees(ctx context.Context) ([]models.Employee, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, email, department, created_at
		FROM employees ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Email, &e.Department, &e.CreatedAt); err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}
	return employees, rows.Err()
}

func (r *Repository) GetEmployee(ctx context.Context, id int64) (*models.Employee, error) {
	var e models.Employee
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, email, department, created_at
		FROM employees WHERE id = ?`, id).
		Scan(&e.ID, &e.Name, &e.Email, &e.Department, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *Repository) CreateAsset(ctx context.Context, req models.CreateAssetRequest) (*models.Asset, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO assets (asset_type, model, serial_number, asset_tag, status, `+"`condition`"+`, notes)
		VALUES (?, ?, ?, ?, 'available', ?, ?)`,
		req.AssetType, req.Model, req.SerialNumber, req.AssetTag, req.Condition, req.Notes)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetAsset(ctx, id)
}

func (r *Repository) GetAsset(ctx context.Context, id int64) (*models.Asset, error) {
	var a models.Asset
	var notes sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT id, asset_type, model, serial_number, asset_tag, status, `+"`condition`"+`, notes, created_at, updated_at
		FROM assets WHERE id = ?`, id).
		Scan(&a.ID, &a.AssetType, &a.Model, &a.SerialNumber, &a.AssetTag, &a.Status, &a.Condition, &notes, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if notes.Valid {
		a.Notes = &notes.String
	}

	assignee, err := r.currentAssignee(ctx, id)
	if err != nil {
		return nil, err
	}
	a.Assignee = assignee
	return &a, nil
}

func (r *Repository) SearchAssets(ctx context.Context, params models.AssetSearchParams) ([]models.Asset, error) {
	query := `
		SELECT a.id, a.asset_type, a.model, a.serial_number, a.asset_tag, a.status, a.` + "`condition`" + `, a.notes, a.created_at, a.updated_at,
		       e.id, e.name, e.email, e.department, e.created_at
		FROM assets a
		LEFT JOIN assignments asn ON asn.asset_id = a.id AND asn.returned_at IS NULL
		LEFT JOIN employees e ON e.id = asn.employee_id
		WHERE 1=1`
	args := []any{}

	if params.Query != "" {
		query += ` AND (a.model LIKE ? OR a.serial_number LIKE ? OR a.asset_tag LIKE ? OR a.asset_type LIKE ?)`
		like := "%" + params.Query + "%"
		args = append(args, like, like, like, like)
	}
	if params.Status != "" {
		query += ` AND a.status = ?`
		args = append(args, params.Status)
	}
	if params.Type != "" {
		query += ` AND a.asset_type = ?`
		args = append(args, params.Type)
	}
	if params.Assignee != "" {
		query += ` AND (e.name LIKE ? OR e.email LIKE ?)`
		like := "%" + params.Assignee + "%"
		args = append(args, like, like)
	}

	query += ` ORDER BY a.updated_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []models.Asset
	for rows.Next() {
		var a models.Asset
		var notes sql.NullString
		var empID sql.NullInt64
		var empName, empEmail, empDept sql.NullString
		var empCreated sql.NullTime

		if err := rows.Scan(
			&a.ID, &a.AssetType, &a.Model, &a.SerialNumber, &a.AssetTag, &a.Status, &a.Condition, &notes, &a.CreatedAt, &a.UpdatedAt,
			&empID, &empName, &empEmail, &empDept, &empCreated,
		); err != nil {
			return nil, err
		}
		if notes.Valid {
			a.Notes = &notes.String
		}
		if empID.Valid {
			a.Assignee = &models.Employee{
				ID:         empID.Int64,
				Name:       empName.String,
				Email:      empEmail.String,
				Department: empDept.String,
				CreatedAt:  empCreated.Time,
			}
		}
		assets = append(assets, a)
	}
	return assets, rows.Err()
}

func (r *Repository) AssignAsset(ctx context.Context, assetID, employeeID int64, notes *string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM assets WHERE id = ? FOR UPDATE`, assetID).Scan(&status); err != nil {
		return err
	}
	if status != string(models.StatusAvailable) {
		return fmt.Errorf("asset is not available for assignment")
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO assignments (asset_id, employee_id, notes) VALUES (?, ?, ?)`,
		assetID, employeeID, notes); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE assets SET status = 'assigned' WHERE id = ?`, assetID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) ReturnAsset(ctx context.Context, assetID int64, condition models.AssetCondition, notes *string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM assets WHERE id = ? FOR UPDATE`, assetID).Scan(&status); err != nil {
		return err
	}
	if status != string(models.StatusAssigned) {
		return fmt.Errorf("asset is not currently assigned")
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE assignments
		SET returned_at = ?, return_condition = ?, notes = COALESCE(?, notes)
		WHERE asset_id = ? AND returned_at IS NULL`,
		time.Now(), condition, notes, assetID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("no open assignment found for asset")
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE assets SET status = 'available', `+"`condition`"+` = ? WHERE id = ?`,
		condition, assetID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) ListAuditLogs(ctx context.Context, entityType string, entityID int64) ([]models.AuditLog, error) {
	query := `
		SELECT id, entity_type, entity_id, action, actor, before_state, after_state, created_at
		FROM audit_logs WHERE 1=1`
	args := []any{}

	if entityType != "" {
		query += ` AND entity_type = ?`
		args = append(args, entityType)
	}
	if entityID > 0 {
		query += ` AND entity_id = ?`
		args = append(args, entityID)
	}
	query += ` ORDER BY created_at DESC LIMIT 200`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var log models.AuditLog
		var before, after sql.NullString
		if err := rows.Scan(&log.ID, &log.EntityType, &log.EntityID, &log.Action, &log.Actor, &before, &after, &log.CreatedAt); err != nil {
			return nil, err
		}
		if before.Valid {
			log.BeforeState = &before.String
		}
		if after.Valid {
			log.AfterState = &after.String
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

func (r *Repository) WriteAudit(ctx context.Context, entityType string, entityID int64, action, actor string, before, after any) error {
	beforeJSON, err := marshalJSON(before)
	if err != nil {
		return err
	}
	afterJSON, err := marshalJSON(after)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO audit_logs (entity_type, entity_id, action, actor, before_state, after_state)
		VALUES (?, ?, ?, ?, ?, ?)`,
		entityType, entityID, action, actor, beforeJSON, afterJSON)
	return err
}

func (r *Repository) ReportSummary(ctx context.Context) (*models.ReportSummary, error) {
	summary := &models.ReportSummary{ByType: map[string]int{}}

	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			SUM(status = 'available'),
			SUM(status = 'assigned'),
			SUM(status = 'maintenance'),
			SUM(status = 'retired')
		FROM assets`).Scan(
		&summary.TotalAssets,
		&summary.AvailableCount,
		&summary.AssignedCount,
		&summary.MaintenanceCount,
		&summary.RetiredCount,
	)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, `SELECT asset_type, COUNT(*) FROM assets GROUP BY asset_type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var assetType string
		var count int
		if err := rows.Scan(&assetType, &count); err != nil {
			return nil, err
		}
		summary.ByType[assetType] = count
	}

	err = r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM assignments
		WHERE returned_at IS NULL AND assigned_at < DATE_SUB(NOW(), INTERVAL 90 DAY)`).
		Scan(&summary.OverdueCount)
	if err != nil {
		return nil, err
	}

	return summary, nil
}

func (r *Repository) currentAssignee(ctx context.Context, assetID int64) (*models.Employee, error) {
	var e models.Employee
	err := r.db.QueryRowContext(ctx, `
		SELECT e.id, e.name, e.email, e.department, e.created_at
		FROM assignments a
		JOIN employees e ON e.id = a.employee_id
		WHERE a.asset_id = ? AND a.returned_at IS NULL
		ORDER BY a.assigned_at DESC LIMIT 1`, assetID).
		Scan(&e.ID, &e.Name, &e.Email, &e.Department, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func marshalJSON(value any) (sql.NullString, error) {
	if value == nil {
		return sql.NullString{}, nil
	}
	bytes, err := json.Marshal(value)
	if err != nil {
		return sql.NullString{}, err
	}
	return sql.NullString{String: string(bytes), Valid: true}, nil
}

func ActorOrDefault(actor string) string {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return "admin@example.com"
	}
	return actor
}
