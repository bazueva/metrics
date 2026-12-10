package grpc

import (
	"context"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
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

		p, ok := peer.FromContext(ctx)
		if !ok || p.Addr == nil {
			return nil, status.Error(codes.PermissionDenied, "доступ запрещен")
		}

		host, _, err := net.SplitHostPort(p.Addr.String())
		if err != nil {
			return nil, status.Error(codes.PermissionDenied, "доступ запрещен")
		}

		ip := net.ParseIP(host)
		if ip == nil || !trustedSubnet.Contains(ip) {
			return nil, status.Error(codes.PermissionDenied, "доступ запрещен")
		}

		return handler(ctx, req)
	}
}
