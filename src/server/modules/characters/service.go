package characters

import (
	"bytes"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

func scanAsset(row pgx.Row) (Asset, error) {
	var asset Asset
	err := row.Scan(&asset.ID, &asset.Key, &asset.Version, &asset.DisplayName, &asset.MIMEType,
		&asset.Width, &asset.Height, &asset.ByteLength, &asset.SHA256, &asset.ImageData,
		&asset.AltText, &asset.Provenance, &asset.Status, &asset.CreatedAt)
	return asset, err
}

const assetColumns = `id::text,stable_key,version,display_name,mime_type,width,height,byte_length,
	sha256,image_data,alt_text,provenance,status,created_at`

func (s *Service) ListActive(ctx context.Context) ([]CatalogItem, error) {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT ON (stable_key) `+assetColumns+` FROM character_assets
		WHERE status='active' ORDER BY stable_key,version DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]CatalogItem, 0)
	for rows.Next() {
		asset, scanErr := scanAsset(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, asset.CatalogItem())
	}
	return items, rows.Err()
}

// ReadForUser returns active bytes, or a retired asset only when the learner currently references it.
func (s *Service) ReadForUser(ctx context.Context, assetID, userID string) (Asset, error) {
	asset, err := scanAsset(s.pool.QueryRow(ctx, `SELECT `+assetColumns+` FROM character_assets a
		WHERE a.id=$1 AND (a.status='active' OR EXISTS (
			SELECT 1 FROM profiles p WHERE p.user_id=$2 AND p.avatar_asset_id=a.id))`, assetID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Asset{}, ErrNotFound
	}
	return asset, err
}

// Import validates and inserts one immutable approved version. An identical rerun is idempotent.
func (s *Service) Import(ctx context.Context, input ImportInput, createdBy *string) (Asset, bool, error) {
	info, err := ValidateImport(input)
	if err != nil {
		return Asset{}, false, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Asset{}, false, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	existing, queryErr := scanAsset(tx.QueryRow(ctx, `SELECT `+assetColumns+` FROM character_assets
		WHERE stable_key=$1 AND version=$2 FOR UPDATE`, input.Key, input.Version))
	if queryErr == nil {
		if !bytes.Equal(existing.SHA256, info.SHA256) || existing.MIMEType != info.MIMEType ||
			existing.Width != info.Width || existing.Height != info.Height {
			return Asset{}, false, ErrConflict
		}
		return existing, false, tx.Commit(ctx)
	}
	if !errors.Is(queryErr, pgx.ErrNoRows) {
		return Asset{}, false, queryErr
	}
	asset, err := scanAsset(tx.QueryRow(ctx, `INSERT INTO character_assets
		(stable_key,version,display_name,mime_type,width,height,byte_length,sha256,image_data,alt_text,provenance,created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING `+assetColumns,
		input.Key, input.Version, input.DisplayName, info.MIMEType, info.Width, info.Height,
		len(input.ImageData), info.SHA256, input.ImageData, input.AltText, input.Provenance, createdBy))
	if err != nil {
		return Asset{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Asset{}, false, err
	}
	return asset, true, nil
}
