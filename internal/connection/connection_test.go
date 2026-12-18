package connection_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/vansLet/uptime-monitor/internal/connection"
)

func makeDummyServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {

		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/bad", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	})

	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
		w.WriteHeader(http.StatusOK)
	})
	return httptest.NewServer(mux)
}

func TestConnection(t *testing.T) {
	serve := makeDummyServer()
	defer serve.Close()
	read := bytes.Buffer{}
	lo := slog.New(slog.NewJSONHandler(&read, &slog.HandlerOptions{}))
	ctx, stop := context.WithCancel(context.Background())
	go func() {
		time.Sleep(time.Second * 3)
		stop()
	}()

	con := connection.NewConnection(lo, 2, ctx, []string{})
	err := con.SendEvent(serve.URL + "/health")
	if err != nil {
		t.Error("error send ping to", serve.URL+"/health")
	}
	err = con.SendEvent(serve.URL + "/bad")
	if err != nil {
		t.Error("error send ping to", serve.URL+"/bad")
	}
	con.Wait()
}

func TestConnOk(t *testing.T) {
	serve := makeDummyServer()
	defer serve.Close()

	read := bytes.Buffer{}
	// defer read.Reset()UnmarshalRead
	lo := slog.New(slog.NewJSONHandler(&read, &slog.HandlerOptions{}))
	ctx, stop := context.WithCancel(context.Background())
	go func() {
		time.Sleep(time.Second * 5)
		stop()
	}()

	con := connection.NewConnection(lo, 2, ctx, []string{})
	err := con.SendEvent(serve.URL + "/health")
	if err != nil {
		t.Fail()
	}
	time.Sleep(time.Second)
	con.Wait()
	err = con.SendEvent(serve.URL + "/health")
	if err == nil {
		t.Fail()
	}

	var result = make(map[string]any, 0)
	err = json.UnmarshalRead(&read, &result)
	if err != nil {
		t.Errorf("parsing to json erro: %v", err)
		return
	}
	if result["level"] == "INFO" && result["status"] == "up" {
	} else {
		t.Error("level serharusnya INFO & status seharusnya up")
	}
}

func TestCloseWorker(t *testing.T) {
	serve := makeDummyServer()
	defer serve.Close()

	read := bytes.Buffer{}
	// defer read.Reset()UnmarshalRead
	lo := slog.New(slog.NewJSONHandler(&read, &slog.HandlerOptions{}))
	ctx, stop := context.WithCancel(context.Background())
	defer stop()

	con := connection.NewConnection(lo, 2, ctx, []string{})
	defer con.Close()

	err := con.SendEvent(serve.URL + "/health")
	if err != nil {
		t.Fail()
	}
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		count := 0

		for {
			if count > 20 {
				break
			}
			err = con.SendEvent(serve.URL + "/health")
			if err != nil {
				count++
			}
		}
	}()
	time.Sleep(time.Millisecond * 500)
	con.Wait()

	time.Sleep(time.Millisecond * 500)
	wg.Wait()

}

func TestConnDown(t *testing.T) {
	serve := makeDummyServer()

	read := bytes.Buffer{}
	lo := slog.New(slog.NewJSONHandler(&read, &slog.HandlerOptions{}))
	ctx, stop := context.WithCancel(context.Background())
	go func() {
		time.Sleep(time.Second * 3)
		stop()
	}()

	con := connection.NewConnection(lo, 2, ctx, []string{})
	err := con.SendEvent(serve.URL + "/bad")
	if err != nil {
		t.Fail()
	}
	con.Wait()

	mpRes := make(map[string]any)
	err = json.UnmarshalRead(&read, &mpRes)
	if err != nil {
		t.Fail()
	}

	if mpRes["level"] == "INFO" && mpRes["code"] == 500.0 && mpRes["status"] == "down" {
		return
	} else {
		t.Fail()
	}
}

func TestConnTimeOut(t *testing.T) {
	serve := makeDummyServer()

	read := bytes.Buffer{}
	lo := slog.New(slog.NewJSONHandler(&read, &slog.HandlerOptions{}))
	ctx, stop := context.WithCancel(context.Background())
	go func() {
		time.Sleep(time.Second * 3)
		stop()
	}()

	con := connection.NewConnection(lo, 2, ctx, []string{}).SetTimeout(500 * time.Millisecond)
	err := con.SendEvent(serve.URL + "/slow")
	if err != nil {
		t.Fail()
	}
	con.Wait()

	mpRes := make(map[string]any)
	err = json.UnmarshalRead(&read, &mpRes)
	if err != nil {
		t.Fail()
	}

	fmt.Println(mpRes)

	if mpRes["level"] == "INFO" && mpRes["status"] == "down" {
		return
	} else {
		t.Fail()
	}
}

func TestConnClose(t *testing.T) {
	serve := makeDummyServer()

	read := bytes.Buffer{}
	lo := slog.New(slog.NewJSONHandler(&read, &slog.HandlerOptions{}))
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() {
		time.Sleep(time.Millisecond * 100)
		serve.CloseClientConnections()
	}()

	con := connection.NewConnection(lo, 2, ctx, []string{})
	err := con.SendEvent(serve.URL + "/slow")
	if err != nil {
		t.Fail()
	}
	con.Wait()

	mpRes := make(map[string]any)
	err = json.UnmarshalRead(&read, &mpRes)
	if err != nil {
		t.Fail()
	}

	fmt.Println(mpRes)

	if mpRes["level"] == "INFO" && mpRes["status"] == "down" {
		return
	} else {
		t.Fail()
	}
}

func TestConnMultiUrl(t *testing.T) {
	serve := makeDummyServer()
	serve2 := makeDummyServer()

	read := bytes.Buffer{}
	lo := slog.New(slog.NewJSONHandler(&read, &slog.HandlerOptions{}))
	ctx, stop := context.WithCancel(context.Background())

	go func() {
		time.Sleep(time.Second * 2)
		serve.Close()
		serve2.Close()
		stop()
	}()

	con := connection.NewConnection(lo, 10, ctx, []string{
		serve.URL + "/health",
		serve2.URL + "/health",
	})
	con.Run()

	go func() {
		con.Wait()
	}()
	go func() {
		con.Wait()
	}()
	go func() {
		con.Wait()
	}()
	con.Wait()
	fmt.Println(read.String())
}
