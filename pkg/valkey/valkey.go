package valkey

import (
	"context"
	"fmt"
	valkeygo "github.com/valkey-io/valkey-go"
)

type ValkeyConnectionArgs struct {
	Host     string
	Port     int
	Password string
}

func GetConnection(args ValkeyConnectionArgs) (valkeygo.Client, error) {
	client, err := valkeygo.NewClient(valkeygo.ClientOption{
		InitAddress: []string{fmt.Sprintf("%s:%d", args.Host, args.Port)},
		Password:    args.Password,
	})

	if err != nil {
		return nil, err
	}

	if err := client.Do(context.Background(), client.B().Ping().Build()).Error(); err != nil {
		client.Close()
		return nil, err
	}

	return client, nil
}
