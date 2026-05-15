package stocks

import (
	"context"
	"fmt"

	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks/sqlc"
	transactor "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/transactor"
	"github.com/jackc/pgx/v5"
)

type (
	DB interface {
		Begin(ctx context.Context) (pgx.Tx, error)
		sqlc.DBTX
	}
)

type postgresRepository struct {
	queries *sqlc.Queries
	db      DB
}

func NewPostgresRepository(db DB) *postgresRepository {
	return &postgresRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *postgresRepository) getQueries(ctx context.Context) *sqlc.Queries {
	if tx, err := transactor.ExtractTx(ctx); err == nil {
		return sqlc.New(tx)
	}

	return r.queries
}

func (r *postgresRepository) Get(ctx context.Context, sku uint32) (uint32, error) {
	queries := r.getQueries(ctx)

	stockRow, err := queries.GetStock(ctx, int32(sku))

	if err != nil {
		return 0, fmt.Errorf("get stock: %w", err)
	}

	return uint32(stockRow.Amount), nil
}
func (r *postgresRepository) Update(ctx context.Context, sku uint32, count uint32) error {
	queries := r.getQueries(ctx)

	err := queries.InsertStock(ctx, sqlc.InsertStockParams{
		Sku:    int32(sku),
		Amount: int32(count),
	})

	if err != nil {
		return fmt.Errorf("update stock: %w", err)
	}
	return nil
}
