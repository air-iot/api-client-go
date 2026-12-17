package core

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

const serviceName = "core"

type Client struct {
	grpcInit lazy.Initializer
	restInit lazy.Initializer

	cc grpc.ClientConnInterface

	conn        *grpc.ClientConn
	restClient  *http.Client
	config      config.Config
	registry    *etcd.Registry
	opts        []grpc.DialOption
	middlewares []middleware.Middleware

	appServiceClient             AppServiceClient
	licenseServiceClient         LicenseServiceClient
	userServiceClient            UserServiceClient
	apiKeyServiceClient          APIKeyServiceClient
	logServiceClient             LogServiceClient
	tableSchemaClient            TableSchemaServiceClient
	tableRecordClient            TableRecordServiceClient
	tableDataClient              TableDataServiceClient
	messageClient                MessageServiceClient
	dataQueryClient              DataQueryServiceClient
	roleClient                   RoleServiceClient
	catalogClient                CatalogServiceClient
	deptClient                   DeptServiceClient
	settingClient                SettingServiceClient
	systemVariablServiceClient   SystemVariableServiceClient
	backupServiceClient          BackupServiceClient
	taskManagerServiceClient     TaskManagerServiceClient
	dashboardClient              DashboardServiceClient
	mediaLibraryClient           MediaLibraryServiceClient
	mediaLibraryDirSettingClient MediaLibraryDirSettingServiceClient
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
	c.appServiceClient = NewAppServiceClient(cc)
	c.licenseServiceClient = NewLicenseServiceClient(cc)
	c.logServiceClient = NewLogServiceClient(cc)
	c.userServiceClient = NewUserServiceClient(cc)
	c.apiKeyServiceClient = NewAPIKeyServiceClient(cc)
	c.tableSchemaClient = NewTableSchemaServiceClient(cc)
	c.tableRecordClient = NewTableRecordServiceClient(cc)
	c.tableDataClient = NewTableDataServiceClient(cc)
	c.messageClient = NewMessageServiceClient(cc)
	c.dataQueryClient = NewDataQueryServiceClient(cc)
	c.roleClient = NewRoleServiceClient(cc)
	c.catalogClient = NewCatalogServiceClient(cc)
	c.deptClient = NewDeptServiceClient(cc)
	c.settingClient = NewSettingServiceClient(cc)
	c.systemVariablServiceClient = NewSystemVariableServiceClient(cc)
	c.backupServiceClient = NewBackupServiceClient(cc)
	c.dashboardClient = NewDashboardServiceClient(cc)
	c.taskManagerServiceClient = NewTaskManagerServiceClient(cc)
	c.mediaLibraryClient = NewMediaLibraryServiceClient(cc)
	c.mediaLibraryDirSettingClient = NewMediaLibraryDirSettingServiceClient(cc)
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
	c.appServiceClient = NewAppServiceClient(cc)
	c.licenseServiceClient = NewLicenseServiceClient(cc)
	c.logServiceClient = NewLogServiceClient(cc)
	c.userServiceClient = NewUserServiceClient(cc)
	c.apiKeyServiceClient = NewAPIKeyServiceClient(cc)
	c.tableSchemaClient = NewTableSchemaServiceClient(cc)
	c.tableRecordClient = NewTableRecordServiceClient(cc)
	c.tableDataClient = NewTableDataServiceClient(cc)
	c.messageClient = NewMessageServiceClient(cc)
	c.dataQueryClient = NewDataQueryServiceClient(cc)
	c.roleClient = NewRoleServiceClient(cc)
	c.catalogClient = NewCatalogServiceClient(cc)
	c.deptClient = NewDeptServiceClient(cc)
	c.settingClient = NewSettingServiceClient(cc)
	c.systemVariablServiceClient = NewSystemVariableServiceClient(cc)
	c.backupServiceClient = NewBackupServiceClient(cc)
	c.dashboardClient = NewDashboardServiceClient(cc)
	c.taskManagerServiceClient = NewTaskManagerServiceClient(cc)
	c.mediaLibraryClient = NewMediaLibraryServiceClient(cc)
	c.mediaLibraryDirSettingClient = NewMediaLibraryDirSettingServiceClient(cc)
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

func (c *Client) GetAppServiceClient() (AppServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.appServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.appServiceClient, nil
}

func (c *Client) GetLicenseServiceClient() (LicenseServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.licenseServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.licenseServiceClient, nil
}

func (c *Client) GetLogServiceClient() (LogServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.logServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.logServiceClient, nil
}

func (c *Client) GetUserServiceClient() (UserServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.userServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.userServiceClient, nil
}

func (c *Client) GetAPIKeyServiceClient() (APIKeyServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.apiKeyServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.apiKeyServiceClient, nil
}

func (c *Client) GetTableSchemaServiceClient() (TableSchemaServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.tableSchemaClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.tableSchemaClient, nil
}

func (c *Client) GetTableRecordServiceClient() (TableRecordServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.tableRecordClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.tableRecordClient, nil
}

func (c *Client) GetTableDataServiceClient() (TableDataServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.tableDataClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.tableDataClient, nil
}

func (c *Client) GetMessageServiceClient() (MessageServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.messageClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.messageClient, nil
}

func (c *Client) GetDataQueryServiceClient() (DataQueryServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.dataQueryClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.dataQueryClient, nil
}

func (c *Client) GetRoleServiceClient() (RoleServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.roleClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.roleClient, nil
}

func (c *Client) GetCatalogServiceClient() (CatalogServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.catalogClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.catalogClient, nil
}

func (c *Client) GetDeptServiceClient() (DeptServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.deptClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.deptClient, nil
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

func (c *Client) GetSystemVariableServiceClient() (SystemVariableServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.systemVariablServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.systemVariablServiceClient, nil
}

func (c *Client) GetBackupServiceClient() (BackupServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.backupServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.backupServiceClient, nil
}

func (c *Client) GetTaskManagerServiceClient() (TaskManagerServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.taskManagerServiceClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.taskManagerServiceClient, nil
}

func (c *Client) GetDashboardServiceClient() (DashboardServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.dashboardClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.dashboardClient, nil
}

func (c *Client) GetMediaLibraryServiceClient() (MediaLibraryServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.mediaLibraryClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.mediaLibraryClient, nil
}

func (c *Client) GetMediaLibraryDirSettingServiceClient() (MediaLibraryDirSettingServiceClient, error) {
	if err := c.grpcInit.Do(c.createConn); err != nil {
		return nil, err
	}
	if c.mediaLibraryDirSettingClient == nil {
		return nil, errors.New("客户端是空")
	}
	return c.mediaLibraryDirSettingClient, nil
}
