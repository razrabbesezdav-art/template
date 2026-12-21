package interceptor

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func Metrics() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		_ = status.Code(err)
		return resp, err
	}
}