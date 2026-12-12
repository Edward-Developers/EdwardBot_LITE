package events

import (
	"EdwardBot_LITE/commands/economy"
	"EdwardBot_LITE/commands/information"
	"EdwardBot_LITE/commands/music"
	"EdwardBot_LITE/commands/settings"
	"EdwardBot_LITE/database"
	"errors"
	"strings"

	"github.com/bwmarrin/discordgo"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

func MessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignorujemy boty (w tym siebie) i wiadomości prywatne — komendy działają
	// tylko na serwerach, a zapytanie do bazy nie idzie przy każdej wiadomości bota.
	if m.Author == nil || m.Author.Bot || m.GuildID == "" {
		return
	}
	if s.State.User != nil && m.Author.ID == s.State.User.ID {
		return
	}

	prefix := "."
	settingsP, err := r.Table("Settings").Get(m.GuildID).Run(database.Session)
	if err == nil {
		defer settingsP.Close()
		var row interface{}
		err = settingsP.One(&row)
		if errors.Is(err, r.ErrEmptyResult) {
			// Brak ustawień (np. serwer dodany po starcie) — tworzymy domyślne.
			database.EnsureSettings(m.GuildID, database.Session)
		} else if err == nil {
			if data, ok := row.(map[string]interface{}); ok {
				if value, ok := data["PREFIX"].(string); ok && value != "" {
					prefix = value
				}
			}
		}
	}

	if !strings.HasPrefix(m.Content, prefix) {
		return
	}
	fields := strings.Fields(strings.TrimSpace(strings.TrimPrefix(m.Content, prefix)))
	if len(fields) == 0 {
		return
	}
	command := strings.ToLower(fields[0])
	args := fields[1:]

	switch command {
	case "ping":
		information.Ping(s, m)
	case "help":
		information.Help(s, m, prefix)
	case "bank", "balance":
		economy.Bank(s, m)
	case "shop":
		economy.Shop(s, m, prefix)
	case "buy":
		economy.Buy(s, m, prefix, args)
	case "inventory", "inv":
		economy.Inventory(s, m, prefix)
	case "pay":
		economy.Pay(s, m, prefix, args)
	case "top":
		economy.Top(s, m, prefix)
	case "work":
		economy.Work(s, m)
	case "prefix":
		settings.Prefix(s, m, args)
	case "play":
		music.Play(s, m, args)
	case "stop":
		music.Stop(s, m)
	}
}
