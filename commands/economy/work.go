package economy

import (
	"EdwardBot_LITE/database"
	"EdwardBot_LITE/structs"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/bwmarrin/discordgo"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

// cooldownSeconds to minimalny odstęp między kolejnymi pracami (1 godzina).
const cooldownSeconds = 3600

func Work(s *discordgo.Session, m *discordgo.MessageCreate) {
	now := time.Now().Unix()
	reward := int64(rand.Intn(60) + 10)

	economies, err := r.Table("Economies").Get(m.Author.ID).Run(database.Session)
	if err != nil {
		return
	}
	defer economies.Close()

	var user structs.EconomyUser
	err = economies.One(&user)

	if errors.Is(err, r.ErrEmptyResult) {
		user = structs.EconomyUser{
			ID:        m.Author.ID,
			COIN:      reward,
			BANK:      0,
			LAST_WORK: now,
		}
		if err := r.Table("Economies").Insert(user).Exec(database.Session); err != nil {
			return
		}
		_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Work +%d, saldo: %d", reward, user.COIN))
		return
	}
	if err != nil {
		return
	}

	if remaining := user.LAST_WORK + cooldownSeconds - now; remaining > 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Pracować możesz znowu za %d min.", (remaining+59)/60))
		return
	}

	// Atomowe zwiększenie salda po stronie bazy — równoległe wywołania
	// nie gubią monet tak jak odczytaj–zmień–zapisz.
	err = r.Table("Economies").Get(m.Author.ID).Update(map[string]interface{}{
		"COIN":      r.Row.Field("COIN").Default(0).Add(reward),
		"LAST_WORK": now,
	}).Exec(database.Session)
	if err != nil {
		return
	}

	_, _ = s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Work +%d, saldo: %d", reward, user.COIN+reward))
}
