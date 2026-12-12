package settings

import (
	"EdwardBot_LITE/database"

	"github.com/bwmarrin/discordgo"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

func Prefix(s *discordgo.Session, m *discordgo.MessageCreate, args []string) {
	if len(args) != 1 {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Użycie: prefix <nowy prefix>, np. prefix !")
		return
	}
	newPrefix := args[0]
	if len(newPrefix) < 1 || len(newPrefix) > 5 {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Prefix musi mieć od 1 do 5 znaków.")
		return
	}

	permissions, err := s.UserChannelPermissions(m.Author.ID, m.ChannelID)
	if err != nil || permissions&discordgo.PermissionManageGuild == 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Do zmiany prefixu potrzebujesz uprawnienia Zarządzanie serwerem.")
		return
	}

	database.EnsureSettings(m.GuildID, database.Session)
	err = r.Table("Settings").Get(m.GuildID).Update(map[string]interface{}{
		"PREFIX": newPrefix,
	}).Exec(database.Session)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się zapisać nowego prefixu.")
		return
	}
	_, _ = s.ChannelMessageSend(m.ChannelID, "Nowy prefix: `"+newPrefix+"`")
}
