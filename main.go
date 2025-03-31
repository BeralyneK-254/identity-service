package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
	"user-service/config"
	"user-service/database"
	"user-service/proto"
	"user-service/repository"
	"user-service/service"
	"user-service/utils"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/cors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// Max request per second per user
const rateLimit = 5

var cfg *config.Config

// -------------------- Rate Limiting --------------------

type RateLimiter struct {
	tokens       int
	lastRefill   time.Time
	refillRate   int
	maxTokens    int
	refillPeriod time.Duration
}

func NewRateLimiter(maxTokens, refillRate int, refillPeriod time.Duration) *RateLimiter {
	return &RateLimiter{
		tokens:       maxTokens,
		lastRefill:   time.Now(),
		refillRate:   refillRate,
		maxTokens:    maxTokens,
		refillPeriod: refillPeriod,
	}
}

func (rl *RateLimiter) AllowRequest() bool {
	now := time.Now()
	elapsed := now.Sub(rl.lastRefill)
	refillTokens := int(elapsed.Seconds()) * rl.refillRate
	if refillTokens > 0 {
		rl.tokens += refillTokens
		if rl.tokens > rl.maxTokens {
			rl.tokens = rl.maxTokens
		}
		rl.lastRefill = now
	}
	if rl.tokens > 0 {
		rl.tokens--
		return true
	}
	return false
}

var rateLimiters = make(map[string]*RateLimiter)

// -------------------- Interceptors --------------------

func AuthInterceptor(ctx context.Context) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "missing metadata")
	}

	method, ok := grpc.Method(ctx)
	if !ok {
		return nil, status.Errorf(codes.Internal, "could not determine method")
	}

	unprotected := map[string]bool{
		"/user.UserService/LoginUser":            true,
		"/user.UserService/RegisterUser":         true,
		"/user.UserService/RegisterAdmin":        true,
		"/user.UserService/RegisterCustomerCare": true,
		"/user.UserService/RegisterBnBOwner":     true,
		"/user.UserService/RequestPasswordReset": true,
		"/user.UserService/ResetPassword":        true,
	}

	if unprotected[method] {
		return ctx, nil
	}

	authHeader := md["authorization"]
	if len(authHeader) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "authorization token not provided")
	}

	token := strings.TrimPrefix(authHeader[0], "Bearer ")
	if token == "" {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token format")
	}

	claims, err := utils.ParseToken(token, false)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	ctx = context.WithValue(ctx, utils.UserIDKey, claims.UserID)
	ctx = context.WithValue(ctx, utils.RoleIDKey, claims.RoleID)

	return ctx, nil
}

func RateLimitInterceptor(ctx context.Context) (context.Context, error) {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Internal, "missing peer information")
	}

	ip, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid address: %v", err)
	}

	limiter, exists := rateLimiters[ip]
	if !exists {
		limiter = NewRateLimiter(rateLimit, rateLimit, time.Second)
		rateLimiters[ip] = limiter
	}

	if !limiter.AllowRequest() {
		return nil, status.Errorf(codes.ResourceExhausted, "too many requests")
	}

	return ctx, nil
}

func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		p, _ := peer.FromContext(ctx)
		ip := ""
		if p != nil {
			ip = p.Addr.String()
		}

		log.Printf("➡️ gRPC Request: Method=%s | IP=%s | Payload=%+v", info.FullMethod, ip, req)

		resp, err := handler(ctx, req)

		duration := time.Since(start)
		if err != nil {
			log.Printf("gRPC Error: Method=%s | Duration=%v | Error=%v", info.FullMethod, duration, err)
		} else {
			log.Printf("gRPC Response: Method=%s | Duration=%v", info.FullMethod, duration)
		}

		return resp, err
	}
}

// Main combined interceptor
func CombinedInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		var err error

		ctx, err = AuthInterceptor(ctx)
		if err != nil {
			return nil, err
		}

		ctx, err = RateLimitInterceptor(ctx)
		if err != nil {
			return nil, err
		}

		return handler(ctx, req)
	}
}

// Helper to chain interceptors (logging -> combined)
func ChainUnaryInterceptors(interceptors ...grpc.UnaryServerInterceptor) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		chain := handler
		for i := len(interceptors) - 1; i >= 0; i-- {
			interceptor := interceptors[i]
			chain = func(currentInterceptor grpc.UnaryServerInterceptor, next grpc.UnaryHandler) grpc.UnaryHandler {
				return func(ctx context.Context, req interface{}) (interface{}, error) {
					return currentInterceptor(ctx, req, info, next)
				}
			}(interceptor, chain)
		}
		return chain(ctx, req)
	}
}

// -------------------- HTTP Gateway --------------------

func StartHTTPServer(ctx context.Context, grpcEndpoint string) {
	mux := runtime.NewServeMux()

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},                               // Allow all origins for development; restrict in production
		AllowedMethods:   []string{"GET", "POST", "OPTIONS", "PATCH"}, // Added PATCH
		AllowedHeaders:   []string{"Content-Type", "Cache-Control", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300, // Preflight cache duration
	})

	// Wrap mux with CORS handler
	handler := c.Handler(mux)

	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	if err := proto.RegisterUserServiceHandlerFromEndpoint(ctx, mux, grpcEndpoint, opts); err != nil {
		log.Fatalf("Failed to start HTTP gateway: %v", err)
	}

	log.Println("HTTP server listening on :9090")
	if err := http.ListenAndServe(":9090", handler); err != nil {
		log.Fatalf("Failed to serve HTTP: %v", err)
	}
}

// -------------------- Main --------------------

func main() {
	cfg = config.LoadConfig()

	db, err := database.InitializeDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	userRepo := repository.NewUserServiceRepository(db)
	userServiceServer := service.NewUserServiceServer(userRepo)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(
			ChainUnaryInterceptors(
				LoggingInterceptor(),
				CombinedInterceptor(),
			),
		),
	)

	proto.RegisterUserServiceServer(grpcServer, userServiceServer)

	lis, err := net.Listen("tcp", cfg.ServerAddress)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	go func() {
		log.Printf("🚀 gRPC server listening on %s", cfg.ServerAddress)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	StartHTTPServer(ctx, cfg.ServerAddress)
}
