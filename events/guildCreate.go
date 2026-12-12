package events

import (
	"EdwardBot_LITE/database"

	"github.com/bwmarrin/discordgo"
)

func GuildCreate(s *discordgo.Session, g *discordgo.GuildCreate) {
	// Nowy serwer dostaje domyślne ustawienia od razu po dołączeniu bota.
	database.EnsureSettings(g.ID, database.Session)
}
