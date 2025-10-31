package args

import (
	"flag"
	"os"
	"telnet/internal/adapter"
	"time"
)


func NewReadArgs() adapter.Config {
	arg := os.Args

	return adapter.Config{
		Host: arg[0],
		Port: arg[1],
		Timeout: *flag.Duration("timeout", time.Second, "Установите timeout"),
	}
}
