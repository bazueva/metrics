package grpc

import (
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func ServerLogger(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()

		response, err := handler(ctx, req)

		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.Duration("duration", time.Since(start)),
			zap.String("status", status.Code(err).String()),
			zap.Strings("ip", metadata.ValueFromIncomingContext(ctx, "x-real-ip")),
		}

		if err != nil {
			logger.Error("Ошибка gRPC-запроса", append(fields, zap.Error(err))...)
		} else {
			logger.Info("gRPC-запрос обработан", fields...)
		}

		return response, err
	}
}
