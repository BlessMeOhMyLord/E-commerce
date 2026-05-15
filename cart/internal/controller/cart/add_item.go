package cart

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *CartServer) AddItem(ctx context.Context, req *cart.AddItemRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	if err := s.itemService.AddItem(ctx, req.UserId, req.Sku, req.Count); err != nil {
		s.logger.Error("AddItem get wrong",
			zap.Int64("userId", req.UserId),
			zap.Uint32("sku", req.Sku),
			zap.Uint32("count", req.Count),
			zap.Error(err))

		switch {
		case errors.Is(err, entity.ErrProductNotFound):
			return nil, status.Errorf(codes.NotFound, "product not found")
		case errors.Is(err, entity.ErrInsufficientStock):
			return nil, status.Errorf(codes.FailedPrecondition, "insufficient stock")
		case errors.Is(err, entity.ErrNotEnoughStock):
			return nil, status.Errorf(codes.FailedPrecondition, "not enough stock")
		default:
			return nil, status.Errorf(codes.Internal, "something get wrong in AddItem: %v", err)
		}
	}

	return &emptypb.Empty{}, nil
}
