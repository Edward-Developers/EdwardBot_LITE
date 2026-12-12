package economy

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

// Bank pokazuje saldo użytkownika (alias: .balance).
func Bank(s *discordgo.Session, m *discordgo.MessageCreate) {
	user, err := ensureUser(m.Author.ID)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się pobrać salda, spróbuj ponownie za chwilę.")
		return
	}
	_, _ = s.ChannelMessageSend(m.ChannelID,
		fmt.Sprintf("💰 Saldo: %d monet\n🏦 Bank: %d monet", user.COIN, user.BANK))
}
