package stocks

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	errStocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/stocks"
	stocksv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type (
	StocksService interface {
		GetStock(ctx context.Context, product entity.Product) (uint32, error)
		SetStock(ctx context.Context, item *entity.OrderItem) error
	}
)

type StocksServer struct {
	stocksv1.UnimplementedStocksServer
	stocksService StocksService
	logger        *zap.Logger
}

func NewStocksServer(logger *zap.Logger, stocksService StocksService) *StocksServer {
	return &StocksServer{
		stocksService: stocksService,
		logger:        logger,
	}
}

func (s *StocksServer) GetStock(ctx context.Context, req *stocksv1.GetStockRequest) (*stocksv1.GetStockResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	count, err := s.stocksService.GetStock(ctx, entity.Product{
		Sku: req.GetSku(),
	})

	if err != nil {
		s.logger.Error("get stock failed", zap.Uint32("sku", req.GetSku()), zap.Error(err))

		return nil, errTransition(err)
	}

	return &stocksv1.GetStockResponse{
		Count: uint64(count),
	}, nil
}

func (s *StocksServer) SetStock(ctx context.Context, req *stocksv1.SetStockRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	err := s.stocksService.SetStock(ctx, &entity.OrderItem{
		Sku:   req.GetSku(),
		Count: uint32(req.GetCount()),
	})
	if err != nil {
		s.logger.Error(
			"set stock failed",
			zap.Uint32("sku", req.GetSku()),
			zap.Uint64("count", req.GetCount()),
			zap.Error(err))

		return nil, errTransition(err)
	}

	return &emptypb.Empty{}, nil
}

func errTransition(err error) error {
	switch {
	case errors.Is(err, errStocks.ErrNoProductStock):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, errStocks.ErrNotEnoughStock):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
