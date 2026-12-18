package handler

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
)

func HealthZ(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err := json.MarshalWrite(w, map[string]any{
		"status": "ok",
	})
	if err != nil {
		fmt.Println("handler send to json error:", err)
		return
	}
}
