package conn

import (
	"context"
	"fmt"
	"io"
	netHttp "net/http"
	"time"

	"github.com/air-iot/errors"
	"github.com/air-iot/logger"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/grpc/resolver/discovery"
	"github.com/go-kratos/kratos/v2/transport/http"
	ggrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/status"

	"github.com/air-iot/api-client-go/v4/config"
	internalError "github.com/air-iot/api-client-go/v4/errors"
	"github.com/air-iot/api-client-go/v4/filter"
)

func timeouts(cfg config.Config) (connect, request time.Duration) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 60
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = cfg.Timeout
	}
	return time.Duration(cfg.ConnectTimeout) * time.Second, time.Duration(cfg.Timeout) * time.Second
}

func CreateConn(serviceName string, cfg config.Config, r *etcd.Registry, opts ...ggrpc.DialOption) (*ggrpc.ClientConn, error) {
	metadataTmp := cfg.Metadata
	addr := cfg.GatewayGrpc
	if srv, ok := cfg.Services[serviceName]; ok {
		if srv.Metadata != nil && len(srv.Metadata) > 0 {
			metadataTmp = srv.Metadata
		}
		if srv.GrpcAddr != "" {
			addr = srv.GrpcAddr
		}
	}
	connectTimeout, requestTimeout := timeouts(cfg)
	if cfg.Limit == 0 {
		cfg.Limit = 100
	}
	opts = append(opts, ggrpc.WithDefaultCallOptions(ggrpc.MaxCallRecvMsgSize(cfg.Limit*1024*1024), ggrpc.MaxCallSendMsgSize(cfg.Limit*1024*1024)))
	logger.Infof("grpc client service=%s connectTimeout=%s requestTimeout=%s", serviceName, connectTimeout, requestTimeout)
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	clientOpts := []grpc.ClientOption{
		grpc.WithMiddleware(tracing.Client(), recovery.Recovery()),
		grpc.WithTimeout(requestTimeout),
	}
	if r != nil {
		addr = fmt.Sprintf("discovery:///%s", serviceName)
		// Kratos 默认将 RPC 超时也用于 Watch 创建。单独配置解析器，限制首次拨号等待。
		builder := discovery.NewBuilder(r,
			discovery.WithInsecure(true),
			discovery.WithTimeout(connectTimeout),
			discovery.PrintDebugLog(cfg.Debug),
		)
		opts = append([]ggrpc.DialOption{ggrpc.WithResolvers(builder)}, opts...)
		clientOpts = append(clientOpts, grpc.WithNodeFilter(filter.Metadata(metadataTmp)))
	}
	clientOpts = append(clientOpts, grpc.WithEndpoint(addr), grpc.WithOptions(opts...))
	cli, err := grpc.DialInsecure(ctx, clientOpts...)
	if err != nil {
		return nil, errors.Wrap(err, "grpc.Dial err")
	}
	if r != nil {
		// 仅等待首个连接就绪。元数据过滤在每次 RPC 选择节点时执行。
		if err := waitForReady(ctx, cli); err != nil {
			_ = cli.Close()
			return nil, errors.Wrap(err, "grpc.Dial err")
		}
	}
	return cli, nil
}

func waitForReady(ctx context.Context, cc *ggrpc.ClientConn) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		state := cc.GetState()
		switch state {
		case connectivity.Ready:
			return nil
		case connectivity.Shutdown:
			return status.Error(codes.Canceled, "grpc: connection closed before ready")
		case connectivity.Idle:
			cc.Connect()
		}
		if !cc.WaitForStateChange(ctx, state) {
			return ctx.Err()
		}
	}
}

func CreateRestConn(serviceName string, cfg config.Config, r *etcd.Registry, middlewares ...middleware.Middleware) (*http.Client, error) {
	metadataTmp := cfg.Metadata
	if srv, ok := cfg.Services[serviceName]; ok {
		if srv.Metadata != nil && len(srv.Metadata) > 0 {
			metadataTmp = srv.Metadata
		}
	}
	connectTimeout, requestTimeout := timeouts(cfg)

	logger.Infof("http client service=%s discovery=%t requestTimeout=%s", serviceName, r != nil, requestTimeout)
	opts := []http.ClientOption{
		http.WithMiddleware(
			recovery.Recovery(),
		),
		http.WithMiddleware(middlewares...),
		http.WithErrorDecoder(func(ctx context.Context, res *netHttp.Response) error {
			if res.StatusCode >= 200 && res.StatusCode <= 299 {
				return nil
			}
			defer func(Body io.ReadCloser) {
				err := Body.Close()
				if err != nil {

				}
			}(res.Body)
			data, err := io.ReadAll(res.Body)
			if err == nil {
				return internalError.ParseBody(res.StatusCode, data)
			}
			return errors.Wrap(err, "未知原因,解析响应错误")
		}),
		http.WithNodeFilter(filter.Metadata(metadataTmp)),
		http.WithTimeout(requestTimeout),
	}
	if r != nil {
		opts = append(opts,
			http.WithEndpoint(fmt.Sprintf("discovery:///%s", serviceName)),
			http.WithDiscovery(r),
			// 首次解析完成后再返回，元数据在请求选址时过滤。
			http.WithBlock(),
		)
	} else {
		connectTimeout = 0
		opts = append(opts, http.WithEndpoint(cfg.Gateway))
	}

	if cfg.KeepAlive {
		tr := &netHttp.Transport{
			DisableKeepAlives: !cfg.KeepAlive, // Explicitly enable keep-alives (default for HTTP/1.1)
			MaxIdleConns:      cfg.MaxIdleConns,
			IdleConnTimeout:   cfg.IdleConnTimeout,
			// Other transport configurations can go here, e.g., TLSClientConfig, Proxy
		}
		opts = append(opts, http.WithTransport(tr))
	}

	return newHTTPClient(connectTimeout, opts...)
}

func newHTTPClient(timeout time.Duration, opts ...http.ClientOption) (*http.Client, error) {
	ctx := context.Background()
	// Watch 会在 NewClient 返回后继续使用 ctx，成功后只停止计时器。
	var timer *time.Timer
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithCancel(ctx)
		timer = time.AfterFunc(timeout, cancel)
	}
	cli, err := http.NewClient(ctx, opts...)
	if timer != nil && !timer.Stop() {
		if cli != nil {
			_ = cli.Close()
		}
		return nil, errors.Wrap(context.DeadlineExceeded, "create http client err")
	}
	if err != nil {
		if cancel != nil {
			cancel()
		}
		return nil, errors.Wrap(err, "create http client err")
	}
	return cli, nil
}
