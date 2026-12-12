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

// Start uruchamia serwer HTTP w tle i zwraca go, żeby main mógł go
// czysto zamknąć przez Shutdown przy sygnale zakończenia.
func Start() *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", greet)
	mux.HandleFunc("/stats", stats)
	server := &http.Server{
		Addr:    ":" + config.WebPort,
		Handler: mux,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Println("błąd serwera HTTP:", err)
		}
	}()
	return server
}
