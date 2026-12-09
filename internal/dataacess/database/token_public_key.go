package database

import (
	"context"
	"database/sql"

	"github.com/doug-martin/goqu/v9"
)

var (
	TabNameTokenPublicKey = goqu.T("token_public_key")
)

const (
	ColNameTokenPublicKeyID        = "id"
	ColNameTokenPublicKeyPublicKey = "public_key"
)

type TokenPublicKey struct {
	ID        uint64 `db:"id"`
	PublicKey string `db:"public_key"`
}

type TokenPublicKeyDataAccessor interface {
	CreatePublicKey(ctx context.Context, tokenPublicKey TokenPublicKey) (uint64, error)
	GetPublicKey(ctx context.Context, id uint64) (TokenPublicKey, error)
	WithDatabase(database Database) TokenPublicKeyDataAccessor
}

type tokenPublicKeyDataAccessor struct {
	database Database
}

func NewTokenPublicKeyDataAccessor(
	database *goqu.Database,
) TokenPublicKeyDataAccessor {
	return &tokenPublicKeyDataAccessor{
		database: database,
	}
}

func (t *tokenPublicKeyDataAccessor) WithDatabase(database Database) TokenPublicKeyDataAccessor {
	return &tokenPublicKeyDataAccessor{
		database: database,
	}
}

func (t *tokenPublicKeyDataAccessor) CreatePublicKey(ctx context.Context, tokenPublicKey TokenPublicKey) (uint64, error) {
	result, err := t.database.
		Insert(TabNameTokenPublicKey).
		Rows(goqu.Record{
			ColNameTokenPublicKeyPublicKey: tokenPublicKey.PublicKey,
		}).
		Executor().
		ExecContext(ctx)
	if err != nil {
		return 0, err
	}

	lastInsertedID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(lastInsertedID), nil
}

func (t *tokenPublicKeyDataAccessor) GetPublicKey(ctx context.Context, id uint64) (TokenPublicKey, error) {
	tokenPublicKey := TokenPublicKey{}
	found, err := t.database.
		From(TabNameTokenPublicKey).
		Where(goqu.C(ColNameTokenPublicKeyID).Eq(id)).
		ScanStructContext(ctx, &tokenPublicKey)
	if err != nil {
		return TokenPublicKey{}, err
	}

	if !found {
		return TokenPublicKey{}, sql.ErrNoRows
	}

	return tokenPublicKey, nil
}
