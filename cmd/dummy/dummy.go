package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/vansLet/uptime-monitor/internal/util"
)

func init() {
	if err := util.SetEnv(".env"); err != nil {
		panic(fmt.Sprintln("panic set env, msg_err:", err))
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		// time.Sleep(time.Second * 4)
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("GET /health2", func(w http.ResponseWriter, r *http.Request) {
		// time.Sleep(time.Second * 4)
		w.WriteHeader(http.StatusFound)
	})

	server := &http.Server{
		ReadTimeout: time.Second * 5,
		Handler:     mux,
		Addr:        "localhost:9090",
	}

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}

}
