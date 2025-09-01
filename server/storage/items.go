package storage

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Item is the database model for a stored secret owned by a user.
type Item struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	EncBlob   []byte
	MetaData  sql.NullString
	CreatedAt time.Time
}

// InsertItem stores a new item for the given user and returns its ID.
func InsertItem(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID, enc []byte, meta string) (uuid.UUID, error) {
	var id uuid.UUID
	err := db.QueryRow(ctx,
		`INSERT INTO vault_items (user_id, enc_blob, meta_data)
         VALUES ($1, $2, $3) RETURNING id`, userID, enc, meta,
	).Scan(&id)
	return id, err
}

// GetItem returns an item by ID for the given user.
func GetItem(ctx context.Context, db *pgxpool.Pool, userID, id uuid.UUID) (*Item, error) {
	row := db.QueryRow(ctx, `
		SELECT id, user_id, enc_blob, meta_data, created_at
		FROM vault_items
		WHERE id=$1 AND user_id=$2`, id, userID)
	var it Item
	if err := row.Scan(&it.ID, &it.UserID, &it.EncBlob, &it.MetaData, &it.CreatedAt); err != nil {
		return nil, err
	}
	return &it, nil
}

// DeleteItem removes an item by ID for the given user. It returns the number
// of affected rows (0 or 1).
func DeleteItem(ctx context.Context, db *pgxpool.Pool, userID, id uuid.UUID) (int64, error) {
	cmd, err := db.Exec(ctx, `
		DELETE FROM vault_items
		WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return 0, err
	}
	return cmd.RowsAffected(), nil
}

// UpdateItem updates enc_blob and/or meta_data for an item. Passing nil means
// the column is left unchanged. It returns the number of affected rows.
func UpdateItem(ctx context.Context, db *pgxpool.Pool, userID, id uuid.UUID, encBlob []byte, meta *sql.NullString) (int64, error) {
	if encBlob == nil && meta == nil {
		return 0, nil
	}
	switch {
	case encBlob != nil && meta != nil:
		cmd, err := db.Exec(ctx, `
			UPDATE vault_items
			SET enc_blob=$3, meta_data=$4
			WHERE id=$1 AND user_id=$2`, id, userID, encBlob, meta)
		if err != nil {
			return 0, err
		}
		return cmd.RowsAffected(), nil
	case encBlob != nil:
		cmd, err := db.Exec(ctx, `
			UPDATE vault_items
			SET enc_blob=$3
			WHERE id=$1 AND user_id=$2`, id, userID, encBlob)
		if err != nil {
			return 0, err
		}
		return cmd.RowsAffected(), nil
	default:
		cmd, err := db.Exec(ctx, `
			UPDATE vault_items
			SET meta_data=$3
			WHERE id=$1 AND user_id=$2`, id, userID, meta)
		if err != nil {
			return 0, err
		}
		return cmd.RowsAffected(), nil
	}
}

// ListItemsFiltered returns a page of items matching the optional filter,
// and the total count for pagination.
func ListItemsFiltered(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID, filter string, limit, offset int) ([]Item, int64, error) {
	var total int64
	err := db.QueryRow(ctx, `
        SELECT COUNT(*)
          FROM vault_items
         WHERE user_id = $1
           AND ($2 = '' OR meta_data ILIKE '%' || $2 || '%')
    `, userID, filter).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := db.Query(ctx,
		`SELECT id, user_id, enc_blob, meta_data, created_at
          FROM vault_items
         WHERE user_id = $1
           AND ($2 = '' OR meta_data ILIKE '%' || $2 || '%')
         ORDER BY created_at DESC
         LIMIT $3 OFFSET $4`, userID, filter, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.UserID, &it.EncBlob, &it.MetaData, &it.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, it)
	}
	return out, total, rows.Err()
}
