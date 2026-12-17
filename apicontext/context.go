package apicontext

import (
	"context"

	"github.com/air-iot/api-client-go/v4/config"
	"google.golang.org/grpc/metadata"
)

type tokenKey struct{}

type projectKey struct{}

func SetToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenKey{}, token)
}

func SetProjectID(ctx context.Context, projectId string) context.Context {
	return context.WithValue(ctx, projectKey{}, projectId)
}

// ResolveProjectID 优先使用显式参数，其次使用上下文，最后使用默认项目。
func ResolveProjectID(ctx context.Context, id string) string {
	if id == "" {
		id, _ = ctx.Value(projectKey{}).(string)
	}
	return config.ResolveProjectID(id)
}

func GetGrpcContext(ctx context.Context, data map[string]string) context.Context {
	md := metadata.New(data)
	if ids := md.Get(config.XRequestProject); len(ids) > 0 {
		md.Set(config.XRequestProject, ResolveProjectID(ctx, ids[0]))
	} else if project, _ := ctx.Value(projectKey{}).(string); project != "" {
		md.Set(config.XRequestProject, project)
	}
	if token, _ := ctx.Value(tokenKey{}).(string); token != "" && len(md.Get(config.XRequestHeaderAuthorization)) == 0 {
		md.Set(config.XRequestHeaderAuthorization, token)
	}
	return metadata.NewOutgoingContext(ctx, md)
}

func GetGrpcInContext(ctx context.Context, data map[string]string) context.Context {
	md := metadata.New(data)
	// 发送 metadata
	// 创建带有meta的context
	return metadata.NewIncomingContext(ctx, md)
}
