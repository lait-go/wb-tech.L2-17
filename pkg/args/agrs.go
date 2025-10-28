package args

import "time"

type args struct {
	Host    string
	Port    string
	Timeout time.Duration `default:"10s"`
}
