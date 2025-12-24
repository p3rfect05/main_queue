package http_client

import (
	"context"
	"main_queue/gen/priorityhttpclient"
)

func (c *Client) GetPriority(ctx context.Context, namespace string, headers map[string]string) (string, error) {
	c.client.GetPriority(ctx, priorityhttpclient.)
}
