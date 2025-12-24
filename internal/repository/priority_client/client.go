package priority_client

import (
	"main_queue/gen/priorityhttpclient"
)

type Client struct {
	client *priorityhttpclient.ClientWithResponses
}

func New(client *priorityhttpclient.ClientWithResponses) *Client {
	return &Client{
		client: client,
	}
}
