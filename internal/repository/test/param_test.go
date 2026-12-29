package test

import (
	"fmt"
	"testing"

	"github.com/vansLet/uptime-monitor/internal/repository"
)

func TestParam(t *testing.T) {
	p := repository.FormatParamSql(13, 5)
	fmt.Println(p)
}

var dum = []repository.ModelResultUrl{
	repository.ModelResultUrl{ID: 1},
	repository.ModelResultUrl{ID: 2},
	repository.ModelResultUrl{ID: 3},
	repository.ModelResultUrl{ID: 4},
	repository.ModelResultUrl{ID: 5},
	repository.ModelResultUrl{ID: 6},
	repository.ModelResultUrl{ID: 7},
	repository.ModelResultUrl{ID: 8},
}

func TestMakerParam(t *testing.T) {
	p, val := repository.MakerParameterResultURLSql(dum[:2]...)
	fmt.Println("param:", "INSERT INTO result_url (target_url_id, status, status_code, latensi_ms, msg_err) VALUES "+p, ",", "val:", val)
}
