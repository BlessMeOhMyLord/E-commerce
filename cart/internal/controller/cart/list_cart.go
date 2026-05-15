package cart

import (
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/entity"
	"github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c *CartServer) ListCart(req *cart.ListCartRequest, stream cart.Cart_ListCartServer) error {
	if err := req.Validate(); err != nil {
		return status.Errorf(codes.InvalidArgument, "%v", err)
	}

	userCart, err := c.cartService.ListCart(stream.Context(), req.GetUserId())
	if err != nil {
		c.logger.Error("list user cart failed",
			zap.Int64("user_id", req.UserId),
			zap.Error(err))
		switch {
		case errors.Is(err, entity.ErrProductNotFound):
			return status.Errorf(codes.NotFound, "something get wrong in ListCart")
		default:
			return status.Errorf(codes.Internal, "something get wrong in ListCart: %v", err)
		}
	}

	if err := stream.Send(converter.FromEntityToProtoItems(userCart.Items)); err != nil {
		return status.Errorf(codes.Internal, "something get wrong in ListCart: %v", err)
	}
	return nil
}
