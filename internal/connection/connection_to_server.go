package connection

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

var defaultInterval = time.Millisecond

var ErrConnClose = errors.New("worker close")

type ConnectionServer struct {
	log *slog.Logger

	inner http.Client

	worker *WorkerConnection

	TargetUrls []string

	IntervalTick time.Duration

	ctx context.Context
}

func NewConnection(log *slog.Logger, size int, ctx context.Context, targetUrl []string) *ConnectionServer {
	cs := &ConnectionServer{
		TargetUrls: targetUrl,
		log:        log,
		inner: http.Client{
			Timeout: time.Second * 5,
		},
		IntervalTick: defaultInterval,
		ctx:          ctx,
	}
	cs.worker = NewConnWorker(log, ctx, &cs.inner, size)

	if cs.worker == nil {
		panic("worker send ping nil")
	}
	return cs
}

func (cs *ConnectionServer) SetTimeout(t time.Duration) *ConnectionServer {
	if t >= time.Millisecond {
		cs.inner.Timeout = t
	}
	return cs
}

func (cs *ConnectionServer) SetTransport(transport *http.Transport) *ConnectionServer {
	cs.inner.Transport = transport
	return cs
}

func (cs *ConnectionServer) SetIntervalTick(duration time.Duration) *ConnectionServer {
	cs.IntervalTick = duration
	if cs.IntervalTick == time.Second*0 {
		cs.IntervalTick = defaultInterval
	}
	return cs
}

func (conn *ConnectionServer) Wait() {
	conn.worker.Stop()
}

func (conn *ConnectionServer) sendEvent() error {
	for _, u := range conn.TargetUrls {
		if err := conn.SendEvent(u); err != nil {
			return err
		}
	}
	return nil
}

func (wc *ConnectionServer) Close() {
	wc.worker.Close()
}

func (conn *ConnectionServer) SendEvent(u string) error {

	if len(u) <= 3 {
		return nil
	}
	if err := conn.worker.Event(u); err != nil {
		return err
	}
	return nil
}

func (conn *ConnectionServer) Run() {
	tick := time.NewTicker(conn.IntervalTick)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if err := conn.sendEvent(); err != nil {
				return
			}
		case <-conn.ctx.Done():
			return
		}
	}
}

func ConnectToServer(wg *sync.WaitGroup, conn *ConnectionServer) {
	wg.Go(func() {
		defer conn.Wait()
		conn.Run()
	})

}

type WorkerConnection struct {
	log *slog.Logger

	c chan string

	ctx context.Context

	stop context.CancelFunc

	close atomic.Bool

	wg *sync.WaitGroup

	worker *workerClient
}

func NewConnWorker(log *slog.Logger, ctx context.Context, child *http.Client, size int) *WorkerConnection {
	if size <= 2 {
		size = 2
	} else if size >= 10 {
		size = 10
	}
	ctx, stop := context.WithCancel(ctx)
	w := &WorkerConnection{
		log:    log,
		c:      make(chan string, size),
		ctx:    ctx,
		stop:   stop,
		close:  atomic.Bool{},
		wg:     &sync.WaitGroup{},
		worker: ReqWorker(child, log),
	}
	w.BackgroundWorker(size)
	return w

}

func (wc *WorkerConnection) handleWithRecover(targetUrl string) {
	defer func() {
		if err := recover(); err != nil {
			wc.log.Error(fmt.Sprintf("worker catch panic: %v", err))
		}
	}()
	wc.worker.Ping(wc.ctx, targetUrl)
}

func (wc *WorkerConnection) BackgroundWorker(size int) {
	for i := range size {
		fmt.Println("Backgroud Worker", i, "Created")
		wc.Task()
	}
}

func (wc *WorkerConnection) Task() {
	wc.wg.Go(
		func() {
			for {
				select {
				case <-wc.ctx.Done():
					return
				case tUrl, ok := <-wc.c:
					if !ok {
						return
					}
					wc.handleWithRecover(tUrl)
				}
			}
		},
	)
}

func (wc *WorkerConnection) IsClose() bool {
	return wc.close.Load()
}

// TODO: Fix me terjadi race condition saat proses closing
func (wc *WorkerConnection) Stop() {
	if wc.close.CompareAndSwap(false, true) {
		wc.stop()
	}
	wc.wg.Wait()
}

func (wc *WorkerConnection) Close() {
	close(wc.c)
}

// TODO: Fix me terjadi race condition saat proses kirim data ke channel menyebabkan panic
func (wc *WorkerConnection) Event(targetUrl string) error {
	if wc.IsClose() {
		return ErrConnClose
	}
	select {
	case <-wc.ctx.Done():
		return wc.ctx.Err()
	case wc.c <- targetUrl:
		return nil
	}

}
