package rpc

import (
	"context"
	// "log"

	pb "GO_with_C++/pkg/pkg"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	Conn   *grpc.ClientConn
	Engine pb.EngineServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		Conn:   conn,
		Engine: pb.NewEngineServiceClient(conn),
	}, nil
}

func (c *Client) CallEngine(data string) (string, error) {
	resp, err := c.Engine.ExecuteAction(context.Background(), &pb.ActionRequest{Payload: data})
	if err != nil {
		return "", err
	}
	return resp.Result, nil
}
