package loms

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller/converter"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	errLoms "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/loms"
	errStocks "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/stocks"
	lomsv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	LomsService interface {
		Create(ctx context.Context, userID int64, items []entity.OrderItem) (int64, error)
		GetOrder(ctx context.Context, orderID int64) (*entity.Order, error)
		UpdateStatus(ctx context.Context, orderID int64, newStatus entity.OrderStatus) error
	}
)

type LomsServer struct {
	lomsv1.UnimplementedLomsServer
	LomsService LomsService
	logger      *zap.Logger
}

type logItem struct {
	SKU   uint32
	Count uint32
}

func NewLomsServer(logger *zap.Logger, lomsService LomsService) *LomsServer {
	return &LomsServer{
		LomsService: lomsService,
		logger:      logger,
	}
}

func (s *LomsServer) CreateOrder(ctx context.Context, req *lomsv1.CreateOrderRequest) (*lomsv1.CreateOrderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	orderID, err := s.LomsService.Create(
		ctx,
		req.GetUserId(),
		converter.CreateOrderItemsFromProto(req.GetItems()),
	)
	if err != nil {
		logItems := make([]logItem, 0, len(req.GetItems()))
		for _, item := range req.GetItems() {
			logItems = append(logItems, logItem{
				SKU:   item.GetSku(),
				Count: item.GetCount(),
			})
		}

		s.logger.Error(
			"create order failed",
			zap.Int64("user_id", req.GetUserId()),
			zap.Int("items_count", len(req.GetItems())),
			zap.Any("items", logItems),
			zap.Error(err),
		)

		switch {
		case errors.Is(err, errStocks.ErrNoProductStock):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, errStocks.ErrNotEnoughStock):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		case errors.Is(err, errLoms.ErrInvalidOrderID), errors.Is(err, errLoms.ErrInvalidStatus):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &lomsv1.CreateOrderResponse{
		OrderId: orderID,
	}, nil
}

func (s *LomsServer) GetOrder(ctx context.Context, req *lomsv1.GetOrderRequest) (*lomsv1.GetOrderResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	order, err := s.LomsService.GetOrder(ctx, req.GetOrderId())
	if err != nil {
		s.logger.Error(
			"get order failed",
			zap.Int64("order_id", req.GetOrderId()),
			zap.Error(err),
		)

		switch {
		case errors.Is(err, errLoms.ErrOrderNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, errLoms.ErrInvalidOrderID), errors.Is(err, errLoms.ErrInvalidStatus):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &lomsv1.GetOrderResponse{
		Status:    converter.OrderStatusToProto(order.Status),
		UserId:    order.UserId,
		Items:     converter.OrderItemsToProto(order.Items),
		CreatedAt: timestamppb.New(order.CreatedAt),
		UpdatedAt: timestamppb.New(order.UpdatedAt),
	}, nil
}

func (s *LomsServer) PayOrder(ctx context.Context, req *lomsv1.PayOrderRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	err := s.LomsService.UpdateStatus(ctx, req.GetOrderId(), entity.ORDER_STATUS_AWAITING_PAYED)
	if err != nil {
		s.logger.Error(
			"pay order failed",
			zap.Int64("order_id", req.GetOrderId()),
			zap.Error(err),
		)

		switch {
		case errors.Is(err, errLoms.ErrOrderNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, errLoms.ErrInvalidStatusTransition):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		case errors.Is(err, errLoms.ErrInvalidOrderID), errors.Is(err, errLoms.ErrInvalidStatus):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &emptypb.Empty{}, nil
}

func (s *LomsServer) CancelOrder(ctx context.Context, req *lomsv1.CancelOrderRequest) (*emptypb.Empty, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	err := s.LomsService.UpdateStatus(ctx, req.GetOrderId(), entity.ORDER_STATUS_AWAITING_CANCELLED)
	if err != nil {
		s.logger.Error(
			"cancel order failed",
			zap.Int64("order_id", req.GetOrderId()),
			zap.Error(err),
		)

		switch {
		case errors.Is(err, errLoms.ErrOrderNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, errLoms.ErrInvalidStatusTransition):
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		case errors.Is(err, errLoms.ErrInvalidOrderID), errors.Is(err, errLoms.ErrInvalidStatus):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &emptypb.Empty{}, nil
}
