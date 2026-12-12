package economy

import (
	"EdwardBot_LITE/database"
	"EdwardBot_LITE/structs"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

// Top pokazuje ranking 10 najbogatszych użytkowników.
func Top(s *discordgo.Session, m *discordgo.MessageCreate, prefix string) {
	cursor, err := r.Table("Economies").
		OrderBy(r.Desc("COIN")).
		Limit(10).
		Run(database.Session)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się pobrać rankingu, spróbuj ponownie za chwilę.")
		return
	}
	defer cursor.Close()

	var users []structs.EconomyUser
	if err := cursor.All(&users); err != nil || len(users) == 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Ranking jest jeszcze pusty — zarób pierwsze monety komendą %swork.", prefix))
		return
	}

	lines := make([]string, 0, len(users))
	for i, user := range users {
		name := "<@" + user.ID + ">"
		if discordUser, err := s.User(user.ID); err == nil && discordUser.Username != "" {
			name = discordUser.Username
		}
		badge := ""
		if ItemCount(user.ITEMS, "mikrofon") > 0 {
			badge = " 🎤"
		}
		lines = append(lines, fmt.Sprintf("%d. %s%s — %d monet", i+1, name, badge, user.COIN))
	}
	_, _ = s.ChannelMessageSend(m.ChannelID, "🏆 Najbogatsi:\n"+strings.Join(lines, "\n"))
}
