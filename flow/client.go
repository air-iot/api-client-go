package flow

import (
	"github.com/air-iot/api-client-go/v4/config"
	"github.com/air-iot/api-client-go/v4/conn"
	"github.com/air-iot/api-client-go/v4/internal/lazy"
	"github.com/air-iot/errors"
	"github.com/air-iot/logger"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v2"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport/http"
	ggrpc "google.golang.org/grpc"
)

const serviceName = "flow"

type Client struct {
	grpcInit lazy.Initializer
	restInit lazy.Initializer

	cc ggrpc.ClientConnInterface

	config      config.Config
	registry    *etcd.Registry
	conn        *ggrpc.ClientConn
	restClient  *http.Client
	opts        []ggrpc.DialOption
	middlewares []middleware.Middleware

	flowTaskClient                 FlowTaskServiceClient
	flowClient                     FlowServiceClient
	flowTriggerRecordServiceClient FlowTriggerRecordServiceClient
}

func NewClient(cfg config.Config, registry *etcd.Registry, cred ggrpc.DialOption, httpCred middleware.Middleware) (*Client, func(), error) {
	c := &Client{
		registry:    registry,
		config:      cfg,
		opts:        []ggrpc.DialOption{cred},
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

func NewLocalClient(cfg config.Config, cc ggrpc.ClientConnInterface) (*Client, func(), error) {
	c := &Client{
		config: cfg,
		cc:     cc,
	}
	c.flowTaskClient = NewFlowTaskServiceClient(cc)
	c.flowClient = NewFlowServiceClient(cc)
	c.flowTriggerRecordServiceClient = NewFlowTriggerRecordServiceClient(cc)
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
	c.flowTaskClient = NewFlowTaskServiceClient(cc)
	c.flowClient = NewFlowServiceClient(cc)
	c.flowTriggerRecordServiceClient = NewFlowTriggerRecordServiceClient(cc)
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

func (c *Client) GetFlowServiceClient() (FlowServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.flowClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.flowClient, nil
}

func (c *Client) GetFlowTaskServiceClient() (FlowTaskServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.flowTaskClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.flowTaskClient, nil
}

func (c *Client) GetFlowTriggerRecordServiceClient() (FlowTriggerRecordServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.flowTriggerRecordServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.flowTriggerRecordServiceClient, nil
}
