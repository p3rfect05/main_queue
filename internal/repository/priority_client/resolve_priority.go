package priority_client

import (
	"context"
	"fmt"
	"main_queue/gen/priorityhttpclient"
)

func (c *Client) GetPriority(ctx context.Context, namespace string, headers map[string]string) (string, error) {
	res, err := c.client.PostPriorityWithResponse(ctx, priorityhttpclient.PostPriorityJSONRequestBody{
		Namespace: namespace,
		Headers:   headers,
	})

	if err != nil {
		return "", fmt.Errorf("error sending request to get priority %w", err)
	}

	switch {
	case res.JSON200 != nil:
		return res.JSON200.Priority, nil
	case res.JSON500 != nil:
		return "", fmt.Errorf("got error response while getting priority %s", res.JSON500.Message)
	default:
		return "", fmt.Errorf("got error response while getting priority, code: %v", res.StatusCode())
	}
}
