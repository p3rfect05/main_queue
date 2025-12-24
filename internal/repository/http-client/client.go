package http_client

import (
	"main_queue/gen/priorityhttpclient"
)

type Client struct {
	client *priorityhttpclient.Client
}

func New(client *priorityhttpclient.Client) *Client {
	return &Client{
		client: client,
	}
}
