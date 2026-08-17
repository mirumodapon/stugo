package valkey

import (
	"context"
	"fmt"
	"time"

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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Do(ctx, client.B().Ping().Build()).Error(); err != nil {
		client.Close()
		return nil, err
	}

	return client, nil
}
