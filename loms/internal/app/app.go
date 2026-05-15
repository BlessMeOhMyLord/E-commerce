package app

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/controller"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/loms"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/product"
	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/repository/stocks"
	lomsUsercase "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usercase/loms"
	productUsercase "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usercase/product"
	stocksUsercase "github.com/igoroutine-courses/microservices.ecommerce.loms/internal/usercase/stocks"
	lomsv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	productv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	stocksv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	lomsRepository := loms.NewInMemoryRepository()
	productRepository := product.NewInMemoryRepository()
	stocksRepository := stocks.NewInMemoryRepository()

	lomsUC := lomsUsercase.NewLomsService(lomsRepository, stocksRepository)
	productUC := productUsercase.NewProductService(productRepository)
	stocksUC := stocksUsercase.NewStocksService(stocksRepository, productRepository)

	API := controller.NewAPI(logger, stocksUC, productUC, lomsUC)

	go runRest(ctx, logger, cfg)
	go runGrpc(logger, API, cfg)

	<-ctx.Done()
	time.Sleep(time.Second)
}

func runRest(ctx context.Context, logger *zap.Logger, cfg *config.Config) {
	mux := grpcruntime.NewServeMux()

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	grpcAddr := net.JoinHostPort("localhost", cfg.GRPC.Port)

	if err := lomsv1.RegisterLomsHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		logger.Error("loms grpc-gateway", zap.Error(err))
		os.Exit(1)
	}
	if err := productv1.RegisterProductServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		logger.Error("product grpc-gateway", zap.Error(err))
		os.Exit(1)
	}
	if err := stocksv1.RegisterStocksHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		logger.Error("stocks grpc-gateway", zap.Error(err))
		os.Exit(1)
	}

	gatewayAddr := ":" + cfg.GRPC.GatewayPort
	logger.Info("http gateway", zap.String("addr", gatewayAddr))
	if err := http.ListenAndServe(gatewayAddr, corsAllowAll(mux)); err != nil {
		logger.Error("http", zap.Error(err))
	}
}

func runGrpc(logger *zap.Logger, api *controller.API, cfg *config.Config) {
	grpcAddr := ":" + cfg.GRPC.Port
	lis, err := net.Listen("tcp", grpcAddr)

	if err != nil {
		logger.Error("grpc listen", zap.Error(err))
		os.Exit(1)
	}

	s := grpc.NewServer()
	reflection.Register(s)
	lomsv1.RegisterLomsServer(s, api.LomsServer)
	productv1.RegisterProductServiceServer(s, api.ProductServer)
	stocksv1.RegisterStocksServer(s, api.StockServer)

	logger.Info("grpc", zap.String("addr", grpcAddr))
	if err := s.Serve(lis); err != nil {
		logger.Error("grpc serve", zap.Error(err))
	}
}

func corsAllowAll(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
