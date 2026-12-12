package economy

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

// Pay przelewa monety innemu użytkownikowi: .pay <@użytkownik> <kwota>.
func Pay(s *discordgo.Session, m *discordgo.MessageCreate, prefix string, args []string) {
	if len(args) < 2 {
		_, _ = s.ChannelMessageSend(m.ChannelID,
			fmt.Sprintf("Użycie: `%spay <@użytkownik> <kwota>`, np. `%spay @Jan 50`.", prefix, prefix))
		return
	}

	recipientID := parseUserID(args[0])
	if recipientID == "" {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Podaj odbiorcę jako wzmiankę, np. `@Jan`.")
		return
	}
	if recipientID == m.Author.ID {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie możesz przelać monet samemu sobie.")
		return
	}

	amount, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil || amount <= 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Kwota musi być dodatnią liczbą całkowitą monet.")
		return
	}

	recipient, err := s.User(recipientID)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie znalazłem takiego użytkownika.")
		return
	}
	if recipient.Bot {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie możesz przelać monet botowi.")
		return
	}

	sender, err := ensureUser(m.Author.ID)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się wykonać przelewu, spróbuj ponownie za chwilę.")
		return
	}
	// Odbiorca bez konta dostaje konto przed przelewem.
	if _, err := ensureUser(recipientID); err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się wykonać przelewu, spróbuj ponownie za chwilę.")
		return
	}

	debited, err := atomicDebit(m.Author.ID, amount)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się wykonać przelewu, spróbuj ponownie za chwilę.")
		return
	}
	if !debited {
		if fresh, err := getUser(m.Author.ID); err == nil {
			sender = fresh
		}
		_, _ = s.ChannelMessageSend(m.ChannelID,
			fmt.Sprintf("Za mało monet: chcesz przelać %d, masz %d, brakuje Ci %d.",
				amount, sender.COIN, amount-sender.COIN))
		return
	}

	if err := credit(recipientID, amount); err != nil {
		// Zwrot nadawcy, żeby monety nie zginęły.
		_ = credit(m.Author.ID, amount)
		_, _ = s.ChannelMessageSend(m.ChannelID, "Przelew się nie udał, monety wróciły na Twoje konto.")
		return
	}

	_, _ = s.ChannelMessageSend(m.ChannelID,
		fmt.Sprintf("✅ Przelano %d monet do %s. Twoje nowe saldo: %d monet.",
			amount, recipient.Username, sender.COIN-amount))
}

// parseUserID wyciąga ID użytkownika ze wzmianki <@123>/<@!123> albo surowego ID.
func parseUserID(arg string) string {
	id := strings.Trim(arg, "<@!>")
	if len(id) < 17 || len(id) > 20 {
		return ""
	}
	for _, c := range id {
		if c < '0' || c > '9' {
			return ""
		}
	}
	return id
}
