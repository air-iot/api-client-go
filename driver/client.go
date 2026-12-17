package driver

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
)

const serviceName = "driver"

type Client struct {
	grpcInit lazy.Initializer
	restInit lazy.Initializer

	cc grpc.ClientConnInterface

	registry    *etcd.Registry
	config      config.Config
	conn        *grpc.ClientConn
	restClient  *http.Client
	opts        []grpc.DialOption
	middlewares []middleware.Middleware

	driverClient                    DriverServiceClient
	driverInstanceServiceClient     DriverInstanceServiceClient
	driverEventCronServiceClient    DriverEventCronServiceClient
	driverInstructCronServiceClient DriverInstructCronServiceClient
	driverInstructServiceClient     DriverInstructServiceClient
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
	c.driverClient = NewDriverServiceClient(cc)
	c.driverInstanceServiceClient = NewDriverInstanceServiceClient(cc)
	c.driverEventCronServiceClient = NewDriverEventCronServiceClient(cc)
	c.driverInstructCronServiceClient = NewDriverInstructCronServiceClient(cc)
	c.driverInstructServiceClient = NewDriverInstructServiceClient(cc)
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
	c.driverClient = NewDriverServiceClient(cc)
	c.driverInstanceServiceClient = NewDriverInstanceServiceClient(cc)
	c.driverEventCronServiceClient = NewDriverEventCronServiceClient(cc)
	c.driverInstructCronServiceClient = NewDriverInstructCronServiceClient(cc)
	c.driverInstructServiceClient = NewDriverInstructServiceClient(cc)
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

func (c *Client) GetDriverServiceClient() (DriverServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.driverClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.driverClient, nil
}

func (c *Client) GetDriverInstanceServiceClient() (DriverInstanceServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.driverInstanceServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.driverInstanceServiceClient, nil
}

func (c *Client) GetDriverEventCronServiceClient() (DriverEventCronServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.driverEventCronServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.driverEventCronServiceClient, nil
}

func (c *Client) GetDriverInstructCronServiceClient() (DriverEventCronServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.driverInstructCronServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.driverInstructCronServiceClient, nil
}

func (c *Client) GetDriverInstructServiceClient() (DriverInstructServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.driverInstructServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.driverInstructServiceClient, nil
}
