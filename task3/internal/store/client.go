package store

import (
	"context"
	"io"
	"time"
	"vyshbuild/internal/api"
)

type Client struct{ client *api.Client }

func NewClient(url string, timeout time.Duration) *Client {
	return &Client{client: api.NewClient(url, timeout)}
}

func (c *Client) Read(ctx context.Context, id string) ([]byte, error) {
	res, err := c.client.Do(ctx, "GET", "/artifacts/"+id, "", nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return io.ReadAll(io.LimitReader(res.Body, api.MaxFile+1))
}

func (c *Client) Save(ctx context.Context, file io.Reader) (string, error) {
	var artifact api.Artifact
	err := c.client.Decode(ctx, "POST", "/artifacts", "application/octet-stream", file, &artifact)
	return artifact.ID, err
}
