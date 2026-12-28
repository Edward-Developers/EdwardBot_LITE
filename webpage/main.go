package webpage

import (
	"EdwardBot_LITE/config"
	"fmt"
	"net"
	"net/http"
	"runtime"

	"github.com/bwmarrin/discordgo"
)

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
// czysto zamknąć przez Shutdown przy sygnale zakończenia. Sesja
// discordgo jest potrzebna panelowi do listy serwerów bota.
func Start(dg *discordgo.Session) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/stats", stats)
	mux.HandleFunc("/login", login)
	mux.HandleFunc("/callback", callback)
	mux.HandleFunc("/logout", logout)
	mux.HandleFunc("/guilds", guildsPage(dg))
	mux.HandleFunc("/guild", guildPage(dg))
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
