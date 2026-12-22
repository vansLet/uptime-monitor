package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/vansLet/uptime-monitor/internal/util"
)

var parentCtx = context.Background()
var pLog = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

func connect(url string) (*sql.DB, error) {
	return sql.Open("pgx", url)
}

func connectDB() (*sql.DB, error) {
	m, err := util.MapEnv(".env_dev")
	if err != nil {
		return nil, err
	}
	return connect(m["DATABASE_URL_DEBUG"])
}

func TestConnectDb(t *testing.T) {
	m, err := util.MapEnv(".env_dev")
	if err != nil {
		t.Error(err)
		return
	}
	db, err := connect(m["DATABASE_URL_DEBUG"])
	if err != nil {
		t.Error(err)
		return
	}
	if db.Ping() != nil {
		t.FailNow()
	}
}

func TestRepository(t *testing.T) {
	db, err := connectDB()
	if err != nil {
		t.Error(err)
		t.FailNow()
	}
	rDB := UrlDB{sLog: pLog, db: db}
	defer db.Close()
	t.Run("crate new table", func(t *testing.T) {
		_, err := db.Exec(TABLE_TARGET_URL)
		if err != nil {
			t.Errorf("gagal membuat table, msg_err: %v", err)
			t.FailNow()
		}
	})

	t.Run(" insert new data", func(t *testing.T) {
		// t.SkipNow()
		n, err := rDB.AddUrl(parentCtx, ModelUrl{Url: "http://google22"})
		if err != nil {
			if errors.Is(err, ErrUrlExists) {
				return
			}
			t.Errorf("failed insert new value, msg_err: %v", err)
			t.FailNow()
		}

		if n.ID == 0 {
			t.Error("id tidak boleh nol")
		}
	})

	t.Run(" delete data is exists", func(t *testing.T) {
		t.SkipNow()
		n, err := rDB.DeleteUrl(parentCtx, 10)
		if err != nil {
			t.Errorf("failed insert new value, msg_err: %v", err)
			t.FailNow()
		}

		if n.ID == 0 {
			t.Error("id tidak boleh nol")
		}

		fmt.Println("data old:", n)
	})
	t.Run(" delete data not exists", func(t *testing.T) {
		t.SkipNow()

		_, err := rDB.DeleteUrl(parentCtx, 11)
		if err == nil {

			t.FailNow()
		}

	})

	t.Run(" get all data ", func(t *testing.T) {
		// t.SkipNow()

		v := rDB.GetAll(parentCtx)
		if len(v) == 0 {
			t.FailNow()
		}
		fmt.Println(v)
	})
}

var data_dum = []ModelUrl{
	{Url: "http:1"},
	{Url: "http:2"},
	{Url: "http:3"},
	{Url: "http:4"},
	{Url: "http:5"},
	{Url: "http:6"},
	{Url: "http:7"},
}

func TestRepositoryWithCache(t *testing.T) {
	db, err := connectDB()
	if err != nil {
		t.Error(err)
		t.FailNow()
	}
	rDB := NullRepositoryUrl{}
	repositoryCache := rDB.WithCache()
	defer db.Close()

	t.Run("test add new target url", func(t *testing.T) {
		t.SkipNow()
		new, err := repositoryCache.AddUrl(parentCtx, data_dum[1])
		if err != nil {
			t.Errorf("add new err: %v", err)
			t.FailNow()
		}

		if data_dum[0].Url != new.Url {
			t.FailNow()
		}
	})

	t.Run("get target url", func(t *testing.T) {
		t.SkipNow()
		data1 := repositoryCache.GetAll(parentCtx)
		fmt.Println(data1)

		data2 := repositoryCache.GetAll(parentCtx)

		fmt.Println(data2)
	})

	t.Run("get target url2", func(t *testing.T) {
		t.SkipNow()
		data1 := repositoryCache.GetAll(parentCtx)
		fmt.Println(data1)

		data2 := repositoryCache.GetAll(parentCtx)

		fmt.Println(data2)
	})

	t.Run("remove url", func(t *testing.T) {
		before := repositoryCache.GetAll(parentCtx)
		fmt.Println("before:", before)
		old, err := repositoryCache.DeleteUrl(parentCtx, 12)
		if err != nil {
			t.Error("err delete:", err)
			t.FailNow()
		}
		fmt.Println("data remove:", old)
		after := repositoryCache.GetAll(parentCtx)
		fmt.Println("after:", after)
	})

	t.Run("check race condition", func(t *testing.T) {
		wg := &sync.WaitGroup{}
		for i := 1; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				repositoryCache.AddUrl(parentCtx, ModelUrl{ID: int64(i), Url: fmt.Sprint("http://", i)})
			}()
			wg.Go(func() {
				time.Sleep(time.Microsecond * 500)
				if (i % 2) == 0 {
					old, _ := repositoryCache.DeleteUrl(parentCtx, int64(i))
					fmt.Println("delete ID:", old.ID)
				}
			})
		}
		wg.Wait()
		data1 := repositoryCache.GetAll(parentCtx)
		fmt.Println("data: ", data1)

	})
}
