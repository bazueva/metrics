package grpc

import (
	"context"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func CheckGRPCIP(trustedSubnet *net.IPNet) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if trustedSubnet == nil {
			return handler(ctx, req)
		}

		values := metadata.ValueFromIncomingContext(ctx, "x-real-ip")
		if len(values) != 1 {
			return nil, status.Error(codes.PermissionDenied, "доступ запрещен")
		}

		ip := net.ParseIP(values[0])
		if ip == nil || !trustedSubnet.Contains(ip) {
			return nil, status.Error(codes.PermissionDenied, "доступ запрещен")
		}

		return handler(ctx, req)
	}
}
