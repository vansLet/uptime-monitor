package request

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var parentCtx = context.Background()

func runDummyServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/bad", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Second * 10)
		w.WriteHeader(http.StatusOK)
	})
	return httptest.NewServer(mux)

}

func TestClientHandler(t *testing.T) {
	server := runDummyServer()
	client := ClientHandler{
		inner: http.Client{
			Timeout: time.Second * 5,
		},
	}

	t.Run("test ping status=ok", func(t *testing.T) {
		resp, err := client.SendPing(parentCtx, "http://asdas"+"/health1")
		if err != nil {
			t.Errorf("ping request err: %v", err)
			return
		}

		if resp.Code != http.StatusOK {
			t.Error("ping status not 200, code:", resp.Code)
			return
		}
	})
	t.Run("test ping status=bad", func(t *testing.T) {
		t.SkipNow()
		resp, err := client.SendPing(parentCtx, server.URL+"/bad")
		if err != nil {
			t.Errorf("ping request err: %v", err)
			return
		}

		if resp.Code != http.StatusInternalServerError {
			t.Error("ping status not 500")
			return
		}
	})

	t.Run("test ping error timeout", func(t *testing.T) {
		t.SkipNow()

		resp, err := client.SendPing(parentCtx, server.URL+"/slow")
		if err != nil {
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Error("err bukan timeout")
				return
			}
		}
		_ = resp
	})

	t.Run("test ping error cancel", func(t *testing.T) {
		t.SkipNow()

		ctx, cancel := context.WithCancel(parentCtx)
		defer cancel()
		go func() {
			time.Sleep(time.Second * 2)
			cancel()
		}()

		resp, err := client.SendPing(ctx, server.URL+"/slow")
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				t.Error("err bukan cancel")
				return
			}
		}
		_ = resp
	})

}
