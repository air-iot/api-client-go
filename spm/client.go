package spm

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

const serviceName = "spm"

type Client struct {
	grpcInit lazy.Initializer
	restInit lazy.Initializer

	cc grpc.ClientConnInterface

	conn       *grpc.ClientConn
	restClient *http.Client

	registry      *etcd.Registry
	config        config.Config
	projectClient ProjectServiceClient
	userClient    UserServiceClient
	settingClient SettingServiceClient
	opts          []grpc.DialOption
	middlewares   []middleware.Middleware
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
	c.projectClient = NewProjectServiceClient(cc)
	c.userClient = NewUserServiceClient(cc)
	c.settingClient = NewSettingServiceClient(cc)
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
	c.projectClient = NewProjectServiceClient(cc)
	c.userClient = NewUserServiceClient(cc)
	c.settingClient = NewSettingServiceClient(cc)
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

func (c *Client) GetProjectServiceClient() (ProjectServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.projectClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.projectClient, nil
}

func (c *Client) GetUserServiceClient() (UserServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.userClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.userClient, nil
}

func (c *Client) GetSettingServiceClient() (SettingServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.settingClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.settingClient, nil
}
