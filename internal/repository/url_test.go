package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/vansLet/uptime-monitor/internal/util"
)

var parentCtx = context.Background()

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
	rDB := UrlDB{db: db}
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
		t.SkipNow()

		v, _ := rDB.GetAll(parentCtx)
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
	rDB := UrlDB{db: db}
	repositoryCache, _ := rDB.WithCache(parentCtx)
	defer func() {
		db.Exec("TRUNCATE target_url;")
		db.Exec("ALTER SEQUENCE IF EXISTS target_url_id_seq RESTART;")
		db.Close()
	}()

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
		data1, _ := repositoryCache.GetAll(parentCtx)
		fmt.Println(data1)

		data2, _ := repositoryCache.GetAll(parentCtx)

		fmt.Println(data2)
	})

	t.Run("get target url2", func(t *testing.T) {
		t.SkipNow()
		data1, _ := repositoryCache.GetAll(parentCtx)
		fmt.Println(data1)

		data2, _ := repositoryCache.GetAll(parentCtx)

		fmt.Println(data2)
	})

	t.Run("remove url", func(t *testing.T) {
		t.SkipNow()
		before, _ := repositoryCache.GetAll(parentCtx)
		fmt.Println("before:", before)
		old, err := repositoryCache.DeleteUrl(parentCtx, 12)
		if err != nil {
			t.Error("err delete:", err)
			t.FailNow()
		}
		fmt.Println("data remove:", old)
		after, _ := repositoryCache.GetAll(parentCtx)
		fmt.Println("after:", after)
	})

	t.Run("check race condition", func(t *testing.T) {

		wg := &sync.WaitGroup{}
		for i := 1; i < 10; i++ {
			wg.Go(func() {
				repositoryCache.AddUrl(parentCtx, ModelUrl{ID: int64(i), Url: fmt.Sprint("http://", i)})
			})

		}
		wg.Wait()
		for i := range 10 {
			if (i % 2) == 0 {
				wg.Go(func() {
					old, err := repositoryCache.DeleteUrl(parentCtx, int64(i))
					if err != nil {
						fmt.Println("Err Delete:", err)
						return
					}
					fmt.Println("Delete:", old.ID)
					fmt.Println()
				})
			} else {
				wg.Go(func() {
					if i == 7 {
						time.Sleep(time.Millisecond * 200)
					}
					data1, _ := repositoryCache.GetAll(parentCtx)
					for _, v := range data1 {
						fmt.Println("index:", i, " Get ID : ", v.ID)
					}
					fmt.Println()
				})
			}
		}
		wg.Wait()
		result, _ := repositoryCache.GetAll(parentCtx)
		fmt.Println("result : ", result)

	})
}
