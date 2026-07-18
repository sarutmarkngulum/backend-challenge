package main

import (
	"context"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	grpchandler "backend-challenge/internal/adapters/handler/grpc"
	"backend-challenge/internal/adapters/handler/grpc/pb"
	httphandler "backend-challenge/internal/adapters/handler/http"
	"backend-challenge/internal/adapters/repository"
	"backend-challenge/internal/core/services"
	"backend-challenge/internal/middleware"

	"go.mongodb.org/mongo-driver/v2/mongo"
	grpcpkg "google.golang.org/grpc"
)

func main() {
	configureLogger()
	cfg := loadConfig()

	ctx, cancel := context.WithTimeout(context.Background(), cfg.mongoConnectTimeout)
	defer cancel()

	client := connectMongo(ctx, cfg.mongoURI)
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("Error disconnecting MongoDB: %v", err)
		}
		log.Println("MongoDB connection closed.")
	}()

	userRepo, userService := buildUserService(client, cfg.databaseName)

	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()
	go logUserCount(workerCtx, userRepo, cfg.userCountLogInterval)

	httpServer := newHTTPServer(cfg.httpAddr, userService)
	grpcServer, grpcListener := newGRPCServer(cfg.grpcAddr, userService)

	startHTTPServer(httpServer)
	startGRPCServer(grpcServer, grpcListener, cfg.grpcAddr)

	waitForShutdownSignal()

	log.Println("Shutting down server...")
	stopWorker()
	shutdownServers(httpServer, grpcServer, cfg.shutdownTimeout)

	log.Println("Server exiting")
}

type appConfig struct {
	mongoURI             string
	databaseName         string
	httpAddr             string
	grpcAddr             string
	mongoConnectTimeout  time.Duration
	shutdownTimeout      time.Duration
	userCountLogInterval time.Duration
}

func loadConfig() appConfig {
	return appConfig{
		mongoURI:             envOrDefault("MONGO_URI", "mongodb://user:1234@localhost:27017/user-management?authSource=admin"),
		databaseName:         envOrDefault("MONGO_DATABASE", "user-management"),
		httpAddr:             listenAddr("PORT", "8080"),
		grpcAddr:             listenAddr("GRPC_PORT", "50051"),
		mongoConnectTimeout:  envDurationSeconds("MONGO_CONNECT_TIMEOUT_SECONDS", 10),
		shutdownTimeout:      envDurationSeconds("SHUTDOWN_TIMEOUT_SECONDS", 5),
		userCountLogInterval: envDurationSeconds("USER_COUNT_LOG_INTERVAL_SECONDS", 10),
	}
}

func connectMongo(ctx context.Context, mongoURI string) *mongo.Client {
	client, err := repository.ConnectMongoDB(ctx, mongoURI)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	log.Println("Connected to MongoDB successfully!")
	return client
}

func buildUserService(client *mongo.Client, databaseName string) (userCounter, *services.UserService) {
	db := client.Database(databaseName)
	userRepo := repository.NewMongoUserRepository(db)
	userService := services.NewUserService(userRepo)

	return userRepo, userService
}

func newHTTPServer(addr string, userService *services.UserService) *http.Server {
	userHandler := httphandler.NewUserHandler(userService)
	router := httphandler.NewRouter(userHandler)

	return &http.Server{
		Addr:    addr,
		Handler: middleware.LoggingMiddleware(router),
	}
}

func newGRPCServer(addr string, userService *services.UserService) (*grpcpkg.Server, net.Listener) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen for gRPC server: %v", err)
	}

	server := grpcpkg.NewServer()
	userpb.RegisterUserServiceServer(server, grpchandler.NewUserServer(userService))

	return server, listener
}

func startHTTPServer(server *http.Server) {
	go func() {
		log.Printf("Starting HTTP server on %s...", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server failed to start: %v", err)
		}
	}()
}

func startGRPCServer(server *grpcpkg.Server, listener net.Listener, addr string) {
	go func() {
		log.Printf("Starting gRPC server on %s...", addr)
		if err := server.Serve(listener); err != nil {
			log.Fatalf("gRPC server failed to start: %v", err)
		}
	}()
}

func waitForShutdownSignal() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
}

func shutdownServers(httpServer *http.Server, grpcServer *grpcpkg.Server, timeout time.Duration) {
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), timeout)
	defer shutdownCancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("HTTP server forced to shutdown: %v", err)
	}

	grpcServer.GracefulStop()
}

func listenAddr(envKey, defaultPort string) string {
	port := os.Getenv(envKey)
	if port == "" {
		port = defaultPort
	}
	if port[0] == ':' {
		return port
	}

	return ":" + port
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func envDurationSeconds(key string, fallbackSeconds int) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return time.Duration(fallbackSeconds) * time.Second
	}

	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		log.Printf("Invalid %s=%q, using default %ds", key, value, fallbackSeconds)
		return time.Duration(fallbackSeconds) * time.Second
	}

	return time.Duration(seconds) * time.Second
}

func configureLogger() {
	options := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}

	if os.Getenv("LOG_FORMAT") == "json" {
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, options)))
		return
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, options)))
}

type userCounter interface {
	CountUsers(ctx context.Context) (int64, error)
}

func logUserCount(ctx context.Context, counter userCounter, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("User count background worker stopped.")
			return
		case <-ticker.C:
			count, err := counter.CountUsers(ctx)
			if err != nil {
				log.Printf("Failed to count users: %v", err)
				continue
			}

			log.Printf("Total users: %d", count)
		}
	}
}
