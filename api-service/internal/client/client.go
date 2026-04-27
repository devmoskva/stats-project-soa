package client

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	statspb "github.com/example/stats-project/proto"
)



type StatsClient struct {
	conn   *grpc.ClientConn
	Client statspb.StatsServiceClient
}




func Dial(addr string) (*StatsClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	
	
	
	
	conn, err := grpc.DialContext(ctx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial %s: %w", addr, err)
	}
	return &StatsClient{
		conn:   conn,
		Client: statspb.NewStatsServiceClient(conn),
	}, nil
}


func (c *StatsClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}
