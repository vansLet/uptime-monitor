package request

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

type ClientHandler struct {
	inner http.Client
}

func (handler *ClientHandler) SendPing(ctx context.Context, target string) (ResultRespone, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", target, http.NoBody)
	if err != nil {
		return ResultRespone{}, fmt.Errorf("gagal membuat request baru, msg_err: %v", err)
	}
	s := time.Now()
	resp, err := handler.inner.Do(req)
	if err != nil {
		return ResultRespone{}, err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	result := ResultRespone{
		Url:     target,
		Code:    resp.StatusCode,
		Latensi: time.Since(s),
	}
	return result, nil
}
