package di

import (
	"main_queue/gen/priorityhttpclient"
)

func (d *DI) GetHTTPPriorityClient() *priorityhttpclient.ClientWithResponses {
	client, err := priorityhttpclient.NewClientWithResponses(d.Config().PriorityHTTPClient.ServerURL)

	if err != nil {
		panic(err)
	}

	return client
}
