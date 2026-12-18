package request

import (
	"context"
	"net/http"
	"time"
)

type SenderServer interface {
	Ping(url string) (ResultRespone, error)

	PingContext(ctx context.Context, url string) (ResultRespone, error)
}

type ResultRespone struct {
	Url     string        `json:"url"`
	Code    int           `json:"code"`
	Latensi time.Duration `json:"latensi"`
}

type RequestServer struct {
	clientHandler ClientHandler
	Timeout       time.Duration
}

var defaultTimeout = time.Second * 5

func DefaultRequestServer(timeout time.Duration) *RequestServer {
	if timeout <= time.Millisecond*200 {
		timeout = defaultTimeout
	}
	c := http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        5,
			MaxIdleConnsPerHost: 5,
			IdleConnTimeout:     time.Minute * 5,
		},
	}
	return NewRequestServer(c, timeout)
}

func NewRequestServer(client http.Client, timeout time.Duration) *RequestServer {
	if timeout <= time.Millisecond*200 {
		timeout = defaultTimeout
	}
	return &RequestServer{
		clientHandler: ClientHandler{
			inner: client,
		},
		Timeout: timeout,
	}
}

func (req *RequestServer) SetTimeout(t time.Duration) *RequestServer {
	if t >= time.Millisecond*200 {
		req.Timeout = t
		req.clientHandler.inner.Timeout = t
	}
	return req
}

func (req *RequestServer) Ping(url string) (ResultRespone, error) {
	ctx, cancel := context.WithTimeout(context.Background(), req.Timeout)
	defer cancel()
	return req.PingContext(ctx, url)
}

func (req *RequestServer) PingContext(ctx context.Context, url string) (ResultRespone, error) {
	return req.clientHandler.SendPing(ctx, url)
}
