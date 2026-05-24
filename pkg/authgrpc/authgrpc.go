package authgrpc

import (
	"context"
	"encoding/json"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

const ServiceName = "fittrack.v1.AuthService"

type ValidateTokenRequest struct {
	AccessToken string `json:"access_token"`
}

type UserRef struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
}

type ValidateTokenResponse struct {
	Valid bool    `json:"valid"`
	User  UserRef `json:"user"`
}

type AuthServiceServer interface {
	ValidateToken(context.Context, *ValidateTokenRequest) (*ValidateTokenResponse, error)
}

type AuthServiceClient interface {
	ValidateToken(ctx context.Context, req *ValidateTokenRequest, opts ...grpc.CallOption) (*ValidateTokenResponse, error)
}

type authServiceClient struct {
	conn grpc.ClientConnInterface
}

func NewAuthServiceClient(conn grpc.ClientConnInterface) AuthServiceClient {
	return &authServiceClient{conn: conn}
}

func (c *authServiceClient) ValidateToken(ctx context.Context, req *ValidateTokenRequest, opts ...grpc.CallOption) (*ValidateTokenResponse, error) {
	opts = append(opts, grpc.CallContentSubtype("json"))
	var out ValidateTokenResponse
	if err := c.conn.Invoke(ctx, "/"+ServiceName+"/ValidateToken", req, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

func RegisterAuthServiceServer(registrar grpc.ServiceRegistrar, server AuthServiceServer) {
	registrar.RegisterService(&grpc.ServiceDesc{
		ServiceName: ServiceName,
		HandlerType: (*AuthServiceServer)(nil),
		Methods: []grpc.MethodDesc{
			{
				MethodName: "ValidateToken",
				Handler:    validateTokenHandler,
			},
		},
	}, server)
}

func validateTokenHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(ValidateTokenRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(AuthServiceServer).ValidateToken(ctx, req)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/" + ServiceName + "/ValidateToken",
	}
	handler := func(ctx context.Context, req any) (any, error) {
		return srv.(AuthServiceServer).ValidateToken(ctx, req.(*ValidateTokenRequest))
	}
	return interceptor(ctx, req, info, handler)
}

type jsonCodec struct{}

func (jsonCodec) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func (jsonCodec) Unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func (jsonCodec) Name() string {
	return "json"
}

func init() {
	encoding.RegisterCodec(jsonCodec{})
}
