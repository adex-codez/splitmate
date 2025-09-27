package repositories

import (
	"context"
	"server/internal/database"
	"server/internal/models"
)

type RefreshTokenRepository struct {
	dbService *database.Service
}

func NewRefreshTokenRepository(db *database.Service) *RefreshTokenRepository {
	return &RefreshTokenRepository{dbService: db}
}

func (r *RefreshTokenRepository) CreateRefreshToken(ctx context.Context, rT models.RefreshToken) (models.RefreshToken, error) {
	var refreshToken models.RefreshToken

	err := r.dbService.DB.QueryRowxContext(ctx, "insert into refresh_token(token_hash, expires_at, revoked) values($1, $2, $3) returning id, token_hash", rT.Token, rT.ExpiresAt, rT.Revoked).StructScan(&refreshToken)

	return refreshToken, err
}

func (r *RefreshTokenRepository) GetRefreshToken(ctx context.Context, tokenHash string) (models.RefreshToken, error) {
	var refreshToken models.RefreshToken

	err := r.dbService.DB.GetContext(ctx, &refreshToken, "select (id, expires_at, token_hash) from refresh_token where token_hash = $1", tokenHash)
	return refreshToken, err
}

func (r *RefreshTokenRepository) UpdateRefreshToken(ctx context.Context, tokenHash string, revoked bool) (int64, error) {
	result, err := r.dbService.DB.ExecContext(ctx, "UPDATE refresh_token SET revoked = $1", revoked, tokenHash)

	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()

	if rowsAffected == 0 {
		return 0, nil
	}

	return 1, nil
}
