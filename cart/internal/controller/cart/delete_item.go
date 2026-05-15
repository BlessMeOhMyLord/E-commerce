package cart

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	cart "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *CartServer) DeleteItem(ctx context.Context, req *cart.DeleteItemRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	if err := s.itemService.DeleteItem(ctx, req.UserId, req.Sku); err != nil {
		s.logger.Error("delete item failed",
			zap.Int64("user_id", req.UserId),
			zap.Uint32("sku", req.Sku),
			zap.Error(err))
		switch {
		case errors.Is(err, entity.ErrNoProductInCart):
			return nil, status.Errorf(codes.NotFound, "product not found in cart")
		default:
			return nil, status.Errorf(codes.Internal, "something get wrong in DeleteItem: %v", err)
		}
	}

	return &emptypb.Empty{}, nil
}
