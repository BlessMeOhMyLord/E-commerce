package product

import (
	"context"
	"errors"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	errProduct "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/errors/product"
	productv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type (
	ProductService interface {
		CreateProduct(ctx context.Context, name string, price uint32) (*entity.Product, error)
		GetProduct(ctx context.Context, sku uint32) (*entity.Product, error)
	}
)

type ProductServer struct {
	productv1.UnimplementedProductServiceServer
	productService ProductService
	logger         *zap.Logger
}

func NewProductServer(logger *zap.Logger, productService ProductService) *ProductServer {
	return &ProductServer{
		productService: productService,
		logger:         logger,
	}
}

func (s *ProductServer) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	product, err := s.productService.CreateProduct(ctx, req.GetName(), req.GetPrice())
	if err != nil {
		s.logger.Error(
			"create product failed",
			zap.String("name", req.GetName()),
			zap.Uint32("price", req.GetPrice()),
			zap.Error(err),
		)

		return nil, errTransition(err)
	}

	return &productv1.CreateProductResponse{
		Sku: product.Sku,
	}, nil
}

func (s *ProductServer) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "%w", err)
	}

	product, err := s.productService.GetProduct(ctx, req.GetSku())
	if err != nil {
		s.logger.Error(
			"get product failed",
			zap.Uint32("sku", req.GetSku()),
			zap.Error(err),
		)

		return nil, errTransition(err)
	}

	return &productv1.GetProductResponse{
		Name:  product.Name,
		Price: product.Price,
	}, nil
}

func errTransition(err error) error {
	switch {
	case errors.Is(err, errProduct.ErrProductNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
