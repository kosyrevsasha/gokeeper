package services

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"kosyrevsasha/gokeeper/server/storage"
)

// CreateItem inserts a new item for userID with the given raw encrypted bytes
// (already base64-decoded by the handler) and meta_data.
func CreateItem(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID, encBlob []byte, meta string) (uuid.UUID, error) {
	if len(encBlob) == 0 {
		return uuid.Nil, errors.New("empty enc_blob")
	}
	if len(meta) > 255 {
		return uuid.Nil, errors.New("meta_data too long")
	}
	return storage.InsertItem(ctx, db, userID, encBlob, meta)
}

// GetItem returns a single item by ID owned by userID.
func GetItem(ctx context.Context, db *pgxpool.Pool, userID, id uuid.UUID) (*storage.Item, error) {
	return storage.GetItem(ctx, db, userID, id)
}

// DeleteItem deletes an item by ID owned by userID. It returns the number
// of affected rows (0 or 1).
func DeleteItem(ctx context.Context, db *pgxpool.Pool, userID, id uuid.UUID) (int64, error) {
	return storage.DeleteItem(ctx, db, userID, id)
}

// UpdateItem updates enc_blob and/or meta_data for an item. Passing nil for a
// field means "do not update this field". It returns the number of affected rows.
func UpdateItem(ctx context.Context, db *pgxpool.Pool, userID, id uuid.UUID, encBlobB64 *string, metaPtr *sql.NullString) (int64, error) {
	if encBlobB64 == nil && metaPtr == nil {
		return 0, errors.New("nothing to update")
	}
	var raw []byte
	if encBlobB64 != nil {
		if *encBlobB64 == "" {
			return 0, errors.New("invalid enc_blob")
		}
		b, err := base64.StdEncoding.DecodeString(*encBlobB64)
		if err != nil || len(b) == 0 {
			return 0, errors.New("invalid enc_blob")
		}
		raw = b
	}
	return storage.UpdateItem(ctx, db, userID, id, rawOrNil(raw), metaPtr)
}

// ListItemsWithFilter returns a page of items matching the filter substring,
// along with the total count for pagination.
func ListItemsWithFilter(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID, filter string, limit, offset int) ([]storage.Item, int64, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return storage.ListItemsFiltered(ctx, db, userID, filter, limit, offset)
}

func rawOrNil(b []byte) []byte {
	if len(b) == 0 {
		return nil
	}
	return b
}
