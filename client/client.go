package client

import (
	"net"
	"time"
)

type Telnet struct {
	Dialer net.Dialer
}

func NewTelnetDialer(timeout int) *Telnet {
	d := net.Dialer{
		Timeout: time.Duration(timeout) * time.Second,
	}
	return &Telnet{
		Dialer: d,
	}
}
