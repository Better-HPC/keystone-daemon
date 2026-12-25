package server

import (
	"net"
	"net/http"
	"time"
)

func Run(
	address string,
	timeout time.Duration,
	tlsCert string,
	tlsKey string,
) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	defer listener.Close()

	srv := &http.Server{
		Handler: BuildHandlers(),
	}

	err = srv.Serve(listener)
	if err != nil {
		return err
	}

	return nil
}
