package valkey

import (
	"context"
	valkeygo "github.com/valkey-io/valkey-go"
	"stugo/internal/config"
	pkgvalkey "stugo/pkg/valkey"
)

type Valkey struct {
	Client valkeygo.Client
}

func NewValkey(cfg *config.ValkeyConfig) (*Valkey, error) {
	client, err := pkgvalkey.GetConnection(pkgvalkey.ValkeyConnectionArgs{
		Host:     cfg.Host,
		Port:     cfg.Port,
		Password: cfg.Password,
	})

	if err != nil {
		return nil, err
	}

	return &Valkey{
		Client: client,
	}, nil
}

func (v *Valkey) Close() {
	v.Client.Close()
}

func (v *Valkey) Ping(ctx context.Context) error {
	return v.Client.Do(ctx, v.Client.B().Ping().Build()).Error()
}
