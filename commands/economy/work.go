package economy

import (
	"EdwardBot_LITE/database"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

// cooldownSeconds to minimalny odstęp między kolejnymi pracami (1 godzina).
const cooldownSeconds = 3600

func Work(s *discordgo.Session, m *discordgo.MessageCreate) {
	now := time.Now().Unix()
	base := int64(rand.Intn(60) + 10)

	user, err := ensureUser(m.Author.ID)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się zapisać pracy, spróbuj ponownie za chwilę.")
		return
	}

	if remaining := user.LAST_WORK + cooldownSeconds - now; remaining > 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Pracować możesz znowu za %d min.", (remaining+59)/60))
		return
	}

	total, laptopBonus, coffeeBonus, coffeeUsed := CalculateWorkReward(base, user.ITEMS)

	update := map[string]interface{}{
		"COIN":      r.Row.Field("COIN").Default(0).Add(total),
		"LAST_WORK": now,
	}
	if coffeeUsed {
		// Kawa zużywana w tej samej aktualizacji co wypłata.
		update["ITEMS"] = itemsTerm(r.Row).Merge(map[string]interface{}{
			"kawa": itemCountTerm(r.Row, "kawa").Sub(1),
		})
	}

	// Warunek cooldownu sprawdzany po stronie bazy — równoległe wywołania
	// nie wypłacą dwa razy ani nie zużyją dwóch kaw.
	res, err := r.Table("Economies").
		Filter(func(row r.Term) r.Term {
			return row.Field("id").Eq(m.Author.ID).
				And(row.Field("LAST_WORK").Default(0).Le(now - cooldownSeconds))
		}).
		Update(update).
		RunWrite(database.Session)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się zapisać pracy, spróbuj ponownie za chwilę.")
		return
	}
	if res.Replaced == 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Pracować możesz znowu za chwilę — cooldown jeszcze trwa.")
		return
	}

	parts := []string{fmt.Sprintf("baza %d", base)}
	if laptopBonus > 0 {
		parts = append(parts, fmt.Sprintf("💻 laptop +%d", laptopBonus))
	}
	if coffeeUsed {
		parts = append(parts, fmt.Sprintf("☕ kawa +%d (zużyta)", coffeeBonus))
	}
	_, _ = s.ChannelMessageSend(m.ChannelID,
		fmt.Sprintf("Work +%d (%s), saldo: %d", total, strings.Join(parts, ", "), user.COIN+total))
}
