package cart

import (
	"context"

	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *CartServer) ClearCart(ctx context.Context, req *cart.ClearCartRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%v", err)
	}

	if err := s.cartService.ClearCart(ctx, req.UserId); err != nil {
		s.logger.Error("clear cart failed",
			zap.Int64("user_id", req.UserId),
			zap.Error(err))
		return nil, status.Errorf(codes.Internal, "Something get wrong in ClearCart: %v", err)
	}

	return &emptypb.Empty{}, nil
}
