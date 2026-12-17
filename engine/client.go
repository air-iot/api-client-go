package engine

import (
	"github.com/air-iot/api-client-go/v4/config"
	"github.com/air-iot/api-client-go/v4/conn"
	"github.com/air-iot/api-client-go/v4/internal/lazy"
	"github.com/air-iot/errors"
	"github.com/air-iot/logger"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc"
	_ "google.golang.org/grpc/health"
)

//
//type Config struct {
//	Host string
//	Port int
//}

const serviceName = "flow-engine"

type FlowRunResponse struct {
	Job string `json:"job"`
}

type Client struct {
	grpcInit lazy.Initializer
	restInit lazy.Initializer

	cc grpc.ClientConnInterface

	config      config.Config
	registry    *etcd.Registry
	conn        *grpc.ClientConn
	restClient  *http.Client
	opts        []grpc.DialOption
	middlewares []middleware.Middleware

	engineServiceClient      EngineServiceClient
	pluginServiceClient      PluginServiceClient
	flowJobCronServiceClient FlowJobCronServiceClient
	flowLogCronServiceClient FlowLogCronServiceClient
}

func NewClient(cfg config.Config, registry *etcd.Registry, cred grpc.DialOption, httpCred middleware.Middleware) (*Client, func(), error) {
	c := &Client{
		registry:    registry,
		config:      cfg,
		opts:        []grpc.DialOption{cred},
		middlewares: []middleware.Middleware{httpCred},
	}
	cleanFunc := func() {
		c.grpcInit.Stop()
		c.restInit.Stop()
		if c.restClient != nil {
			if err := c.restClient.Close(); err != nil {
				logger.Errorf("rest close error: %s", err.Error())
			}
		}
		if c.conn != nil {
			if err := c.conn.Close(); err != nil {
				logger.Errorf("grpc close error: %s", err.Error())
			}
		}
	}
	return c, cleanFunc, nil
}

func NewLocalClient(cfg config.Config, cc grpc.ClientConnInterface) (*Client, func(), error) {
	c := &Client{
		config: cfg,
		cc:     cc,
	}
	c.engineServiceClient = NewEngineServiceClient(cc)
	c.pluginServiceClient = NewPluginServiceClient(cc)
	c.flowJobCronServiceClient = NewFlowJobCronServiceClient(cc)
	c.flowLogCronServiceClient = NewFlowLogCronServiceClient(cc)
	cleanFunc := func() {}
	return c, cleanFunc, nil
}

func (c *Client) createConn() error {
	if c.cc != nil {
		return nil
	}
	cc, err := conn.CreateConn(serviceName, c.config, c.registry, c.opts...)
	if err != nil {
		return err
	}
	c.engineServiceClient = NewEngineServiceClient(cc)
	c.pluginServiceClient = NewPluginServiceClient(cc)
	c.flowJobCronServiceClient = NewFlowJobCronServiceClient(cc)
	c.flowLogCronServiceClient = NewFlowLogCronServiceClient(cc)
	c.conn = cc
	return nil
}

func (c *Client) createRestConn() error {
	cc, err := conn.CreateRestConn(serviceName, c.config, c.registry, c.middlewares...)
	if err != nil {
		return err
	}
	c.restClient = cc
	return nil
}

func (c *Client) GetRestClient() (*http.Client, error) {
	if err := c.restInit.Do(c.createRestConn); err != nil {
		return nil, err
	}
	return c.restClient, nil
}

func (c *Client) GetDataServiceClient() (EngineServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.engineServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.engineServiceClient, nil
}

func (c *Client) GetPluginServiceClient() (PluginServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.pluginServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.pluginServiceClient, nil
}

func (c *Client) GetFlowJobCronServiceClient() (FlowJobCronServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.flowJobCronServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.flowJobCronServiceClient, nil
}

func (c *Client) GetFlowLogCronServiceClient() (FlowLogCronServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.flowLogCronServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.flowLogCronServiceClient, nil
}
