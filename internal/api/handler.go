package api

import (
	"fmt"
	"net/http"
)

func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK);
	fmt.Fprint(w, "Zookeeper is healthy!!!");
}
