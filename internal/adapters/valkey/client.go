package valkey

import (
	"github.com/valkey-io/valkey-go"
)

type Config struct {
	Addr     string
	Password string
	Username string
}

func NewClient(cfg Config) (valkey.Client, error) {
	opt := valkey.ClientOption{
		InitAddress: []string{cfg.Addr},
	}
	if cfg.Password != "" {
		opt.Password = cfg.Password
	}
	if cfg.Username != "" {
		opt.Username = cfg.Username
	}
	return valkey.NewClient(opt)
}
