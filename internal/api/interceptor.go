package api

import (
	"context"
	"strings"

	"github.com/codercollo/cicada/internal/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type authContextKey struct{}

type AuthPrincipal struct {
	UserID int64
	Role   string
}

func PrincipalFromContext(ctx context.Context) (AuthPrincipal, bool) {
	p, ok := ctx.Value(authContextKey{}).(AuthPrincipal)
	return p, ok
}

func AuthUnaryInterceptor(maker *auth.TokenMaker, publicMethods map[string]bool) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		vals := md.Get("authorization")
		if len(vals) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization header")
		}
		token := strings.TrimPrefix(vals[0], "Bearer ")
		token = strings.TrimSpace(token)
		if token == "" || token == vals[0] && !strings.HasPrefix(vals[0], "Bearer ") {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization scheme")
		}

		payload, err := maker.VerifyToken(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
		}

		ctx = context.WithValue(ctx, authContextKey{}, AuthPrincipal{
			UserID: payload.UserID,
			Role:   payload.Role,
		})
		return handler(ctx, req)
	}
}
