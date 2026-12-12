package database

import (
	"EdwardBot_LITE/structs"
	"fmt"

	"github.com/bwmarrin/discordgo"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

// EnsureSettings tworzy domyślne ustawienia serwera, jeśli jeszcze ich nie ma.
// Istniejący wiersz (konflikt klucza) nie jest błędem.
func EnsureSettings(guildID string, session *r.Session) {
	err := r.Table("Settings").Insert(structs.Settings{
		ID:     guildID,
		PREFIX: ".",
	}).Exec(session)
	if err != nil && !r.IsConflictErr(err) {
		fmt.Println("błąd tworzenia ustawień serwera", guildID, err)
	}
}

func DefaultSettings(g []*discordgo.Guild, session *r.Session) {
	for _, guild := range g {
		// Błąd jednego serwera nie przerywa tworzenia ustawień dla pozostałych.
		EnsureSettings(guild.ID, session)
	}
}
