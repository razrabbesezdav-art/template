package push

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pushv1 "github.com/razrabbesezdav-art/template/internal/generated/push/v1"
)

type Client struct {
	conn    *grpc.ClientConn
	client  pushv1.PushServiceClient
	timeout time.Duration
	logger  *slog.Logger
}

func NewClient(addr string, timeout time.Duration, logger *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial push grpc: %w", err)
	}

	return &Client{
		conn:    conn,
		client:  pushv1.NewPushServiceClient(conn),
		timeout: timeout,
		logger:  logger,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) RequestPosition(ctx context.Context, driverID uuid.UUID, tripID uuid.UUID) error {
	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	_, err := c.client.SendPush(callCtx, &pushv1.SendPushRequest{
		RequestId:   uuid.NewString(),
		RecipientId: driverID.String(),
		Kind:        pushv1.PushKind_PUSH_KIND_REQUEST_POSITION,
		Data: map[string]string{
			"trip_id": tripID.String(),
		},
	})
	if err != nil {
		st, _ := status.FromError(err)
		switch st.Code() {
		case codes.Unavailable:
			c.logger.Error("push service unavailable",
				slog.String("trip_id", tripID.String()),
				slog.String("driver_id", driverID.String()),
				slog.String("code", st.Code().String()),
			)
		case codes.DeadlineExceeded:
			c.logger.Error("push service deadline exceeded",
				slog.String("trip_id", tripID.String()),
				slog.String("driver_id", driverID.String()),
				slog.String("code", st.Code().String()),
			)
		case codes.ResourceExhausted:
			c.logger.Error("push service resource exhausted",
				slog.String("trip_id", tripID.String()),
				slog.String("driver_id", driverID.String()),
				slog.String("code", st.Code().String()),
			)
		default:
			c.logger.Error("push service call failed",
				slog.String("trip_id", tripID.String()),
				slog.String("driver_id", driverID.String()),
				slog.String("code", st.Code().String()),
				slog.String("error", st.Message()),
			)
		}
		return fmt.Errorf("send push: %w", err)
	}

	return nil
}