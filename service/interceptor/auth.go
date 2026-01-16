package interceptor

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type githubTokenKeyType struct{}

var GithubTokenKey = githubTokenKeyType{}

func AuthInterceptor(
	ctx context.Context,
	req interface{},
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(
			codes.Unauthenticated,
			"missing metadata",
		)
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Error(
			codes.Unauthenticated,
			"authorization header is required",
		)
	}

	auth := authHeaders[0]

	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return nil, status.Error(
			codes.Unauthenticated,
			"authorization header must be in format: Bearer <token>",
		)
	}

	githubToken := strings.TrimSpace(auth[len(prefix):])
	if githubToken == "" {
		return nil, status.Error(
			codes.Unauthenticated,
			"github token is empty in authorization header",
		)
	}

	ctx = context.WithValue(ctx, GithubTokenKey, githubToken)

	return handler(ctx, req)
}
