package restapi

import (
	"context"
	"net"

	"github.com/danielgtaylor/huma/v2"
)

type Client struct {
	IP        string
	UserAgent string
}

type clientKey struct{}

func WithClient(ctx context.Context, c Client) context.Context {
	return context.WithValue(ctx, clientKey{}, c)
}

func ClientFrom(ctx context.Context) Client {
	c, _ := ctx.Value(clientKey{}).(Client)

	return c
}

func clientMiddleware(ctx huma.Context, next func(huma.Context)) {
	host, _, err := net.SplitHostPort(ctx.RemoteAddr())
	if err != nil {
		host = ctx.RemoteAddr()
	}

	client := Client{IP: host, UserAgent: ctx.Header("User-Agent")}
	next(huma.WithContext(ctx, WithClient(ctx.Context(), client)))
}
