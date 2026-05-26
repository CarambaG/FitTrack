package handler

import (
	"context"

	"fittrack/pkg/authgrpc"
	"fittrack/services/auth-service/internal/service"
)

type GRPCHandler struct {
	service *service.Service
}

func NewGRPC(service *service.Service) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) ValidateToken(ctx context.Context, req *authgrpc.ValidateTokenRequest) (*authgrpc.ValidateTokenResponse, error) {
	userID, role, err := h.service.ValidateToken(ctx, req.AccessToken)
	if err != nil {
		return &authgrpc.ValidateTokenResponse{Valid: false}, nil
	}
	return &authgrpc.ValidateTokenResponse{
		Valid: true,
		User: authgrpc.UserRef{
			UserID: userID,
			Role:   role,
		},
	}, nil
}
