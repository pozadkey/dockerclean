package docker

import (
	"context"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

func NewClient() (*client.Client, error) {
	return client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
}

func Ping(cli *client.Client) error {
	_, err := cli.Ping(context.Background())
	return err
}

func DiskUsage(ctx context.Context, cli *client.Client) (*types.DiskUsage, error) {
	du, err := cli.DiskUsage(ctx, types.DiskUsageOptions{})
	if err != nil {
		return nil, err
	}
	return &du, nil
}
