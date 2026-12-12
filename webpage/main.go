package webpage

import (
	"EdwardBot_LITE/config"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"time"
)

func greet(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprintf(w, "Hello World! %s", time.Now())
	if err != nil {
		return
	}
}

// stats pokazuje zużycie pamięci tylko zapytaniom z localhost
func stats(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	_, err = fmt.Fprint(w, m.TotalAlloc/1024/1024)
	if err != nil {
		return
	}
}

func Start() {
	http.HandleFunc("/", greet)
	http.HandleFunc("/stats", stats)
	err := http.ListenAndServe(":"+config.WebPort, nil)
	if err != nil {
		return
	}
}
