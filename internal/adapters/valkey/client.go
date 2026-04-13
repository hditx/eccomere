package valkey

import (
	"github.com/valkey-io/valkey-go"
)

func NewClient(addr string) *valkey.Client {
	return valkey.NewClient(&valkey.Options{
		Addr: addr,
	})
}
