package api_client_go

import (
	"context"

	"github.com/air-iot/api-client-go/v4/api"
	"github.com/air-iot/api-client-go/v4/apicontext"
	"github.com/air-iot/api-client-go/v4/config"
	"github.com/air-iot/errors"
	"github.com/air-iot/json"
)

func (c *Client) CreateSync(ctx context.Context, projectId string, createData, result interface{}) error {
	projectId = apicontext.ResolveProjectID(ctx, projectId)
	if createData == nil {
		return errors.New("插入数据为空")
	}
	cli, err := c.SyncClient.GetSyncServiceClient()
	if err != nil {
		return err
	}
	bts, err := json.Marshal(createData)
	if err != nil {
		return errors.Wrap(err, "序列化插入数据错误")
	}
	res, err := cli.Create(
		apicontext.GetGrpcContext(ctx, map[string]string{config.XRequestProject: projectId}),
		&api.CreateRequest{Data: bts})
	if _, err := parseRes(err, res, result); err != nil {
		return err
	}
	return nil
}

// QuerySync Sync
func (c *Client) QuerySync(ctx context.Context, projectId string, query, result interface{}) (int, error) {
	projectId = apicontext.ResolveProjectID(ctx, projectId)
	bts, err := json.Marshal(query)
	if err != nil {
		return 0, errors.Wrap(err, "序列化查询参数错误")
	}
	cli, err := c.SyncClient.GetSyncServiceClient()
	if err != nil {
		return 0, err
	}
	res, err := cli.Query(
		apicontext.GetGrpcContext(ctx, map[string]string{config.XRequestProject: projectId}),
		&api.QueryRequest{Query: bts})
	if _, err := parseRes(err, res, result); err != nil {
		return 0, err
	}
	return int(res.GetCount()), nil
}

func (c *Client) GetSync(ctx context.Context, projectId, id string, result interface{}) ([]byte, error) {
	projectId = apicontext.ResolveProjectID(ctx, projectId)
	if id == "" {
		return nil, errors.New("id为空")
	}
	cli, err := c.SyncClient.GetSyncServiceClient()
	if err != nil {
		return nil, err
	}
	res, err := cli.Get(
		apicontext.GetGrpcContext(ctx, map[string]string{config.XRequestProject: projectId}),
		&api.GetOrDeleteRequest{Id: id})
	return parseRes(err, res, result)
}

func (c *Client) UpdateSync(ctx context.Context, projectId, id string, updateData, result interface{}) error {
	projectId = apicontext.ResolveProjectID(ctx, projectId)
	if id == "" {
		return errors.New("id为空")
	}
	if updateData == nil {
		return errors.New("更新数据为空")
	}
	cli, err := c.SyncClient.GetSyncServiceClient()
	if err != nil {
		return err
	}
	bts, err := json.Marshal(updateData)
	if err != nil {
		return errors.Wrap(err, "序列化更新数据错误")
	}
	res, err := cli.Update(
		apicontext.GetGrpcContext(ctx, map[string]string{config.XRequestProject: projectId}),
		&api.UpdateRequest{Id: id, Data: bts})
	if _, err := parseRes(err, res, result); err != nil {
		return err
	}
	return nil
}

func (c *Client) DeleteSync(ctx context.Context, projectId, id string, result interface{}) error {
	projectId = apicontext.ResolveProjectID(ctx, projectId)
	if id == "" {
		return errors.New("id为空")
	}
	cli, err := c.SyncClient.GetSyncServiceClient()
	if err != nil {
		return err
	}

	res, err := cli.Delete(
		apicontext.GetGrpcContext(ctx, map[string]string{config.XRequestProject: projectId}),
		&api.GetOrDeleteRequest{Id: id})
	if _, err := parseRes(err, res, result); err != nil {
		return err
	}
	return nil
}

func (c *Client) ReplaceSync(ctx context.Context, projectId, id string, updateData, result interface{}) error {
	projectId = apicontext.ResolveProjectID(ctx, projectId)
	if id == "" {
		return errors.New("id为空")
	}
	if updateData == nil {
		return errors.New("更新数据为空")
	}
	cli, err := c.SyncClient.GetSyncServiceClient()
	if err != nil {
		return err
	}
	bts, err := json.Marshal(updateData)
	if err != nil {
		return errors.Wrap(err, "序列化更新数据错误")
	}
	res, err := cli.Replace(
		apicontext.GetGrpcContext(ctx, map[string]string{config.XRequestProject: projectId}),
		&api.UpdateRequest{Id: id, Data: bts})
	if _, err := parseRes(err, res, result); err != nil {
		return err
	}
	return nil
}
