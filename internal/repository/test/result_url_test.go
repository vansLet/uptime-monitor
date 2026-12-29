package test

import (
	"fmt"
	"testing"
	"time"

	"github.com/vansLet/uptime-monitor/internal/repository"
)

// Pgx Menagkap error dari constraint table dari kiri sampai kanan, tapi untuk foreign key di cek terahkir

var listResultURL = []repository.ModelResultUrl{
	repository.ModelResultUrl{IDTargetUrl: 1, Status: "Up", StatusCode: 200, LatensiMs: time.Second.Milliseconds()},
	repository.ModelResultUrl{IDTargetUrl: 2, Status: "Up", StatusCode: 200, LatensiMs: time.Second.Milliseconds()},
	repository.ModelResultUrl{IDTargetUrl: 1, Status: "", StatusCode: 200, LatensiMs: time.Second.Milliseconds()},
	repository.ModelResultUrl{IDTargetUrl: 1, Status: "UP", StatusCode: 0, LatensiMs: time.Second.Milliseconds()},
	repository.ModelResultUrl{IDTargetUrl: 1, Status: "Down", StatusCode: -1, LatensiMs: time.Second.Milliseconds()},
	repository.ModelResultUrl{IDTargetUrl: 1, Status: "", StatusCode: -1, LatensiMs: time.Second.Milliseconds()},
}

func TestResultUrl(t *testing.T) {
	db, err := connectDB()
	if err != nil {
		t.Fatal("gagal connect ke database")
	}
	defer db.Close()

	r := repository.DBResultUrl{DB: db}
	t.Run("insert result_url success", func(t *testing.T) {
		_, err := r.SaveResult(parentCtx, listResultURL[0])
		if err != nil {
			t.Error("error created new result_url, err:", err)
		}
	})

	t.Run("insert result_url failed cannot found target_url", func(t *testing.T) {
		_, err := r.SaveResult(parentCtx, listResultURL[1])
		if err == nil {
			t.Error("seharusnya terjadi error")
			return
		}
		pgxErr, ok := repository.IntoErrorPgx(err)
		if !ok {
			t.Error("seharusnya error dari driver pgxError")
			return
		} else {
			if pgxErr.Code != repository.ForeignKeyViolation {
				t.Error("error harus dari Foreign-Key")
			}
		}
	})

	t.Run("insert result_url failed constraint check from status", func(t *testing.T) {
		_, err := r.SaveResult(parentCtx, listResultURL[2])
		if err == nil {
			t.Error("seharusnya terjadi error")
			return
		}
		pgxErr, ok := repository.IntoErrorPgx(err)
		if !ok {
			t.Error("seharusnya error dari driver pgxError")
			return
		} else {
			if pgxErr.Code != repository.CheckViolation {
				t.Error("error harus dari Check constraint")
			}
		}
	})

	t.Run("insert many result_url success ", func(t *testing.T) {
		_, err := r.SaveManyResult(parentCtx, listResultURL[0], listResultURL[3])
		if err != nil {
			t.Error("error created new result_url, err:", err)
		}
	})

	t.Run("insert many result_url failed 1 element data invalid ", func(t *testing.T) {
		_, err := r.SaveManyResult(parentCtx, listResultURL...)
		if err == nil {
			t.Error("seharusnya terjadi error")
		}

	})

	t.Run("insert result_url success if status_code zero", func(t *testing.T) {
		_, err := r.SaveResult(parentCtx, listResultURL[3])
		if err != nil {
			t.Error("error created new result_url, err:", err)
		}
	})

	t.Run("insert result_url failed constraint check from status_code negatif value", func(t *testing.T) {
		_, err := r.SaveResult(parentCtx, listResultURL[4])
		if err == nil {
			t.Error("seharusnya terjadi error")
			return
		}
		pgxErr, ok := repository.IntoErrorPgx(err)
		if !ok {
			t.Error("seharusnya error dari driver pgxError")
			return
		} else {
			if pgxErr.Code != repository.CheckViolation {
				t.Error("error harus dari Check constraint")
			}
		}
	})

	t.Run("get result_url if target_id exists", func(t *testing.T) {
		v, err := r.GetResult(parentCtx, 1, 10)
		if err != nil {
			t.Fatal("error :", err)
		}
		if len(v) == 0 {
			t.Error("values data kosong")
		}
	})

	t.Run("get result_url if target_id not exists", func(t *testing.T) {
		v, err := r.GetResult(parentCtx, 2, 10)
		if err != nil {
			t.Fatal("error :", err)
		}
		if len(v) != 0 {
			t.Error("values seharusnya kosong")
		}
	})
	db.Close()
	t.Run("get result_url if close db", func(t *testing.T) {
		_, err := r.GetResult(parentCtx, 2, 10)
		if err == nil {
			t.Fatal("seharusnya terjadi error ")
		}
		fmt.Println(err)
	})

}
