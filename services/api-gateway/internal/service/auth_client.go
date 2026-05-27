package service

import (
	"context"
	"fmt"
	"time"

	"fittrack/pkg/authgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthClient struct {
	conn   *grpc.ClientConn
	client authgrpc.AuthServiceClient
}

func NewAuthClient(addr string) (*AuthClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.CallContentSubtype("json")),
	)
	if err != nil {
		return nil, fmt.Errorf("create auth grpc client: %w", err)
	}
	return &AuthClient{conn: conn, client: authgrpc.NewAuthServiceClient(conn)}, nil
}

func (c *AuthClient) ValidateToken(ctx context.Context, token string) (*authgrpc.ValidateTokenResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return c.client.ValidateToken(ctx, &authgrpc.ValidateTokenRequest{AccessToken: token})
}

func (c *AuthClient) Close() error {
	return c.conn.Close()
}
