package connection

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

type workerClient struct {
	c   *http.Client
	log *slog.Logger
}

func ReqWorker(c *http.Client, l *slog.Logger) *workerClient {
	return &workerClient{c: c, log: l}
}

func (worker *workerClient) Ping(ctx context.Context, to string) {
	if to == "" {
		return
	}
	ctx, stop := context.WithTimeout(ctx, worker.c.Timeout)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, "GET", to, http.NoBody)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return
		}
		worker.log.Error("create-client-request", "msg_err", err)
		return
	}
	start := time.Now()
	respone, err := worker.c.Do(req)
	if err != nil {
		worker.parseErrRespone(start, err, to)
		return
	}
	defer respone.Body.Close()
	discardResponeBody(respone.Body)
	worker.parseResponeSuccess(start, respone.StatusCode, to)
}

func discardResponeBody(r io.Reader) {
	io.Copy(io.Discard, io.LimitReader(r, 1024*5))
}

func (worker *workerClient) parseResponeSuccess(clock time.Time, code int, u string) {

	latensi := time.Since(clock).String()
	if code >= 400 {
		worker.log.Info("server error", "url", u, "status", "down", "code", code, "latensi", latensi)
	} else {
		worker.log.Info("server respone", "url", u, "status", "up", "code", code, "latensi", latensi)
	}
}

func (worker *workerClient) parseErrRespone(clock time.Time, e error, u string) {
	latensi := time.Since(clock).String()
	err, ok := e.(*url.Error)
	if !ok {
		worker.log.Error("unkown error", "url", u, "msg_err", e)
		return
	}
	if errors.Is(err.Err, context.Canceled) {
		worker.log.Info("request cancel", "url", u)
		return
	}
	if errors.Is(err.Err, context.DeadlineExceeded) || err.Timeout() {
		worker.log.Info("request time out", "url", u, "status", "down", "latensi", latensi)
		return
	}
	worker.log.Info("server not responding", "url", u, "status", "down", "latensi", latensi)
}
