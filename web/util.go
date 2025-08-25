package web

import (
	"fmt"
	"net/http"
	"time"
)

// Ping returns the health of the node
func Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(fmt.Sprintf("%d", time.Now().Unix())))
}
