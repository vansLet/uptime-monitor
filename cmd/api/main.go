package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/vansLet/uptime-monitor/internal/connection"
	"github.com/vansLet/uptime-monitor/internal/handler"
	"github.com/vansLet/uptime-monitor/internal/util"
)

func init() {
	err := util.SetEnv(".env")
	if err != nil {
		panic(fmt.Sprintln("set Env error:", err))
	}
}

func getHost() string {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost"
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "8080"
	}
	return addr + ":" + host
}

func parseTargetUrl(u string) ([]string, error) {
	s := strings.Split(u, ",")
	result := make([]string, 0, len(s))
	for _, rawUrl := range s {
		_, err := url.Parse(rawUrl)
		if err != nil {
			return []string{}, fmt.Errorf("%v not valid url", rawUrl)
		}
		result = append(result, strings.TrimSpace(rawUrl))
	}
	return result, nil
}

func main() {
	emptyCtx := context.Background()
	slg := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))
	ctx, cancel := signal.NotifyContext(emptyCtx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	wg := &sync.WaitGroup{}
	addr := getHost()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.HealthZ)

	slg.Info("server running", "address", addr)
	server := &http.Server{
		Addr:              addr,
		ReadTimeout:       time.Second * 5,
		WriteTimeout:      time.Second * 10,
		IdleTimeout:       time.Second * 60,
		ReadHeaderTimeout: time.Second * 5,
		Handler:           mux,
	}

	errChan := make(chan error)
	wg.Go(func() {
		handleShutDown(ctx, slg, errChan, server)
	})
	interval, err := strconv.Atoi(os.Getenv("CHECK_INTERVAL"))
	if err != nil {
		interval = 5
	}

	urlTarget := os.Getenv("URL_TARGET")
	if urlTarget == "" {
		fmt.Println("url target belum di-set")
		os.Exit(1)
		return
	}

	urls, err := parseTargetUrl(urlTarget)
	if err != nil {
		fmt.Println(err)
		return
	}

	clientConn := connection.NewConnection(slg, 7, ctx, urls).SetIntervalTick(time.Second * time.Duration(interval)).SetTransport(&http.Transport{
		MaxIdleConns:        3,
		MaxIdleConnsPerHost: 3,
		MaxConnsPerHost:     10,
		IdleConnTimeout:     time.Second * 10,
	})

	connection.ConnectToServer(wg, clientConn)

	if err := server.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}
	wg.Wait()
	slg.Info("server success shutdown")
}

func handleShutDown(ctx context.Context, log *slog.Logger, errFromServer <-chan error, server *http.Server) {
	select {
	case err := <-errFromServer:
		if err != nil {
			log.Error("err server cannot listen", "msg_err", err)
			os.Exit(1)
		}
		return
	case <-ctx.Done():
		{
			log.Info("server memulai proses shutdown...")
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
			defer cancel()
			if err := server.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
				slog.Warn("server failed shutdown", "msg_err", err)
				slog.Warn("server close secara paksa")
				if closeErr := server.Close(); closeErr != nil && !errors.Is(closeErr, http.ErrServerClosed) {
					slog.Error("server.Close() error", "msg_err", closeErr)
					os.Exit(1)
					return
				}
			}
			return
		}
	}
}
