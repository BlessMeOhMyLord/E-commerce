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
	lomsAdapter "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/loms/grpc"
	productAdapter "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/adapter/product/grpc"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/config"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/controller"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/repository/cart"
	cart2 "github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/cart"
	"github.com/igoroutine-courses/microservices.ecommerce.cart/internal/usecase/item"
	cartv1 "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/cart/api/cart/v1"
	lomspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/loms/v1"
	productpb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/product/v1"
	stockspb "github.com/igoroutine-courses/microservices.ecommerce.pkg/generated/loms/api/stocks/v1"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func Run(logger *zap.Logger, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	lomsConn, err := grpc.NewClient(
		cfg.Clients.LOMSGrpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		logger.Fatal("failed to connect to server", zap.Error(err))
	}

	defer func(conn *grpc.ClientConn) {
		_ = conn.Close()
	}(lomsConn)

	lomsClient := lomsAdapter.NewLOMSClient(lomspb.NewLomsClient(lomsConn), stockspb.NewStocksClient(lomsConn))
	productClient := productAdapter.NewProductClient(productpb.NewProductServiceClient(lomsConn))

	cartRepository := cart.NewInMemoryCartRepository()

	cartUC := cart2.NewCartService(cartRepository, productClient, lomsClient)
	itemUC := item.NewItemService(cartRepository, productClient, lomsClient)

	API := controller.New(logger, itemUC, cartUC)

	go runRest(ctx, logger, cfg)
	go runGrpc(logger, cfg, API)

	<-ctx.Done()
	time.Sleep(time.Second)
}

func runRest(ctx context.Context, logger *zap.Logger, cfg *config.Config) {
	mux := grpcruntime.NewServeMux()

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	grpcAddr := net.JoinHostPort("localhost", cfg.GRPC.Port)
	if err := cartv1.RegisterCartHandlerFromEndpoint(ctx, mux, grpcAddr, opts); err != nil {
		logger.Error("cart grpc-gateway", zap.Error(err))
		os.Exit(1)
	}

	gatewayAddr := ":" + cfg.GRPC.GatewayPort
	logger.Info("http gateway", zap.String("addr", gatewayAddr))
	if err := http.ListenAndServe(gatewayAddr, corsAllowAll(mux)); err != nil {
		logger.Error("http", zap.Error(err))
	}
}

func runGrpc(logger *zap.Logger, cfg *config.Config, ctrl *controller.API) {
	grpcAddr := ":" + cfg.GRPC.Port
	lis, err := net.Listen("tcp", grpcAddr)

	if err != nil {
		logger.Error("grpc listen", zap.Error(err))
		os.Exit(1)
	}

	s := grpc.NewServer()
	reflection.Register(s)
	cartv1.RegisterCartServer(s, ctrl.CartServer)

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
