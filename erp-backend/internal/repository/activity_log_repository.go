package repository

import (
	"encoding/json"
	"erp-backend/internal/domain"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type activityLogRepository struct {
	db *sqlx.DB
}

func NewActivityLogRepository(db *sqlx.DB) domain.ActivityLogRepository {
	return &activityLogRepository{db: db}
}

// ============================================
// ACTIVITY LOG METHODS
// ============================================

func (r *activityLogRepository) GetAll(filter domain.ActivityLogFilter) ([]domain.ActivityLog, error) {
	// Initialize with empty slice instead of nil
	logs := make([]domain.ActivityLog, 0)

	query := `
		SELECT
			id, user_id, user_email, user_role, action,
			entity_type, entity_id, entity_name, description,
			old_data, new_data, ip_address, user_agent, created_at
		FROM activity_log
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *filter.UserID)
		argCount++
	}

	if filter.Action != nil && *filter.Action != "" {
		query += fmt.Sprintf(" AND action = $%d", argCount)
		args = append(args, *filter.Action)
		argCount++
	}

	if filter.EntityType != nil && *filter.EntityType != "" {
		query += fmt.Sprintf(" AND entity_type = $%d", argCount)
		args = append(args, *filter.EntityType)
		argCount++
	}

	if filter.EntityID != nil {
		query += fmt.Sprintf(" AND entity_id = $%d", argCount)
		args = append(args, *filter.EntityID)
		argCount++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	if filter.Search != nil && *filter.Search != "" {
		searchPattern := "%" + strings.ToLower(*filter.Search) + "%"
		query += fmt.Sprintf(" AND (LOWER(description) LIKE $%d OR LOWER(entity_name) LIKE $%d)", argCount, argCount)
		args = append(args, searchPattern)
		argCount++
	}

	query += " ORDER BY created_at DESC LIMIT 1000"

	rows, err := r.db.Queryx(query, args...)
	if err != nil {
		return logs, fmt.Errorf("failed to get activity logs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var log domain.ActivityLog
		var oldDataJSON, newDataJSON []byte

		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.UserEmail,
			&log.UserRole,
			&log.Action,
			&log.EntityType,
			&log.EntityID,
			&log.EntityName,
			&log.Description,
			&oldDataJSON,
			&newDataJSON,
			&log.IPAddress,
			&log.UserAgent,
			&log.CreatedAt,
		)
		if err != nil {
			return logs, fmt.Errorf("failed to scan activity log: %w", err)
		}

		// Parse JSONB fields
		if oldDataJSON != nil {
			if err := json.Unmarshal(oldDataJSON, &log.OldData); err != nil {
				log.OldData = nil
			}
		}

		if newDataJSON != nil {
			if err := json.Unmarshal(newDataJSON, &log.NewData); err != nil {
				log.NewData = nil
			}
		}

		logs = append(logs, log)
	}

	return logs, nil
}

func (r *activityLogRepository) GetByID(id uuid.UUID) (*domain.ActivityLog, error) {
	var log domain.ActivityLog
	var oldDataJSON, newDataJSON []byte

	query := `
		SELECT
			id, user_id, user_email, user_role, action,
			entity_type, entity_id, entity_name, description,
			old_data, new_data, ip_address, user_agent, created_at
		FROM activity_log
		WHERE id = $1
	`

	err := r.db.QueryRow(query, id).Scan(
		&log.ID,
		&log.UserID,
		&log.UserEmail,
		&log.UserRole,
		&log.Action,
		&log.EntityType,
		&log.EntityID,
		&log.EntityName,
		&log.Description,
		&oldDataJSON,
		&newDataJSON,
		&log.IPAddress,
		&log.UserAgent,
		&log.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get activity log by id: %w", err)
	}

	// Parse JSONB
	if oldDataJSON != nil {
		if err := json.Unmarshal(oldDataJSON, &log.OldData); err != nil {
			log.OldData = nil
		}
	}

	if newDataJSON != nil {
		if err := json.Unmarshal(newDataJSON, &log.NewData); err != nil {
			log.NewData = nil
		}
	}

	return &log, nil
}

func (r *activityLogRepository) GetByUserID(userID uuid.UUID, limit int) ([]domain.ActivityLog, error) {
	if limit <= 0 {
		limit = 100
	}

	logs := make([]domain.ActivityLog, 0)

	query := `
		SELECT
			id, user_id, user_email, user_role, action,
			entity_type, entity_id, entity_name, description,
			old_data, new_data, ip_address, user_agent, created_at
		FROM activity_log
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := r.db.Queryx(query, userID, limit)
	if err != nil {
		return logs, fmt.Errorf("failed to get activity logs by user: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var log domain.ActivityLog
		var oldDataJSON, newDataJSON []byte

		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.UserEmail,
			&log.UserRole,
			&log.Action,
			&log.EntityType,
			&log.EntityID,
			&log.EntityName,
			&log.Description,
			&oldDataJSON,
			&newDataJSON,
			&log.IPAddress,
			&log.UserAgent,
			&log.CreatedAt,
		)
		if err != nil {
			return logs, fmt.Errorf("failed to scan activity log: %w", err)
		}

		if oldDataJSON != nil {
			json.Unmarshal(oldDataJSON, &log.OldData)
		}

		if newDataJSON != nil {
			json.Unmarshal(newDataJSON, &log.NewData)
		}

		logs = append(logs, log)
	}

	return logs, nil
}

func (r *activityLogRepository) GetByEntity(entityType string, entityID uuid.UUID) ([]domain.ActivityLog, error) {
	logs := make([]domain.ActivityLog, 0)

	query := `
		SELECT
			id, user_id, user_email, user_role, action,
			entity_type, entity_id, entity_name, description,
			old_data, new_data, ip_address, user_agent, created_at
		FROM activity_log
		WHERE entity_type = $1 AND entity_id = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Queryx(query, entityType, entityID)
	if err != nil {
		return logs, fmt.Errorf("failed to get activity logs by entity: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var log domain.ActivityLog
		var oldDataJSON, newDataJSON []byte

		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.UserEmail,
			&log.UserRole,
			&log.Action,
			&log.EntityType,
			&log.EntityID,
			&log.EntityName,
			&log.Description,
			&oldDataJSON,
			&newDataJSON,
			&log.IPAddress,
			&log.UserAgent,
			&log.CreatedAt,
		)
		if err != nil {
			return logs, fmt.Errorf("failed to scan activity log: %w", err)
		}

		if oldDataJSON != nil {
			json.Unmarshal(oldDataJSON, &log.OldData)
		}

		if newDataJSON != nil {
			json.Unmarshal(newDataJSON, &log.NewData)
		}

		logs = append(logs, log)
	}

	return logs, nil
}

func (r *activityLogRepository) Create(log *domain.ActivityLog) error {
	oldDataJSON, err := json.Marshal(log.OldData)
	if err != nil {
		oldDataJSON = []byte("null")
	}

	newDataJSON, err := json.Marshal(log.NewData)
	if err != nil {
		newDataJSON = []byte("null")
	}

	query := `
		INSERT INTO activity_log
			(user_id, user_email, user_role, action, entity_type,
			 entity_id, entity_name, description, old_data, new_data,
			 ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at
	`

	err = r.db.QueryRow(
		query,
		log.UserID,
		log.UserEmail,
		log.UserRole,
		log.Action,
		log.EntityType,
		log.EntityID,
		log.EntityName,
		log.Description,
		oldDataJSON,
		newDataJSON,
		log.IPAddress,
		log.UserAgent,
	).Scan(&log.ID, &log.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create activity log: %w", err)
	}
	return nil
}