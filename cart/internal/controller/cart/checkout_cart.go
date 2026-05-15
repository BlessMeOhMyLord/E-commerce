package cart

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *CartServer) CheckoutCart(ctx context.Context, req *cart.CheckoutCartRequest) (*cart.CheckoutCartResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	orderId, err := s.cartService.CreateOrder(ctx, req.UserId)
	if err != nil {
		s.logger.Error("checkoutCart get wrong",
			zap.Int64("user_id", req.UserId),
			zap.Error(err))

		switch {
		case errors.Is(err, entity.ErrEmptyCart):
			return nil, status.Errorf(codes.FailedPrecondition, "empty cart")
		case errors.Is(err, entity.ErrNotEnoughStock):
			return nil, status.Errorf(codes.FailedPrecondition, "not enough stock")
		case errors.Is(err, entity.ErrInsufficientStock):
			return nil, status.Errorf(codes.FailedPrecondition, "insufficient stock")
		default:
			return nil, status.Errorf(codes.Internal, "something get wrong in CheckoutCart: %v", err)
		}
	}

	return &cart.CheckoutCartResponse{
		OrderId: orderId,
	}, nil
}
