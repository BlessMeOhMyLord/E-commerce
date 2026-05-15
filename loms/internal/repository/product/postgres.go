package product

import (
	"context"
	"fmt"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	sqlc "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product/sqlc"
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

func (r *postgresRepository) Get(ctx context.Context, sku uint32) (*entity.Product, error) {
	queries := r.getQueries(ctx)

	productRow, err := queries.GetProduct(ctx, int64(sku))

	if err != nil {
		return nil, fmt.Errorf("error getting product: %w", err)
	}

	return &entity.Product{
		Sku:   sku,
		Price: uint32(productRow.Price),
		Name:  productRow.Name,
	}, nil
}

func (r *postgresRepository) Insert(ctx context.Context, name string, price uint32) (*entity.Product, error) {
	queries := r.getQueries(ctx)

	productRow, err := queries.InsertProduct(ctx, sqlc.InsertProductParams{
		Name:  name,
		Price: int64(price),
	})

	if err != nil {
		return nil, fmt.Errorf("Insert product: %w", err)
	}

	return &entity.Product{
		Sku:   uint32(productRow.Sku),
		Name:  productRow.Name,
		Price: uint32(productRow.Price),
	}, nil
}
