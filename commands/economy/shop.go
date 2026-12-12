package economy

import (
	"EdwardBot_LITE/database"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
	r "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

// Shop pokazuje katalog sklepu wraz z saldem i posiadanymi przedmiotami.
func Shop(s *discordgo.Session, m *discordgo.MessageCreate, prefix string) {
	user, err := ensureUser(m.Author.ID)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się otworzyć sklepu, spróbuj ponownie za chwilę.")
		return
	}

	fields := make([]*discordgo.MessageEmbedField, 0, len(ShopCatalog))
	for _, item := range ShopCatalog {
		owned := ItemCount(user.ITEMS, item.ID)
		ownedText := ""
		if owned > 0 {
			ownedText = fmt.Sprintf("\nPosiadasz: %d", owned)
		}
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:  fmt.Sprintf("%s %s — %d monet", item.Emoji, item.Name, item.Price),
			Value: fmt.Sprintf("%s\nKup: `%sbuy %s`%s", item.Effect(), prefix, item.ID, ownedText),
		})
	}

	embed := &discordgo.MessageEmbed{
		Type:        "rich",
		Title:       "🛒 Sklep",
		Description: fmt.Sprintf("Twoje saldo: **%d monet**. Bonusy z laptopa i kawy liczą się od bazowej wypłaty .work i dodają się do siebie.", user.COIN),
		Fields:      fields,
	}
	_, _ = s.ChannelMessageSendEmbed(m.ChannelID, embed)
}

// Buy kupuje przedmiot ze sklepu: .buy <id lub nazwa>.
func Buy(s *discordgo.Session, m *discordgo.MessageCreate, prefix string, args []string) {
	if len(args) == 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID,
			fmt.Sprintf("Użycie: `%sbuy <przedmiot>`, np. `%sbuy kawa`. Listę pokazuje `%sshop`.", prefix, prefix, prefix))
		return
	}

	item, ok := FindItem(strings.Join(args, " "))
	if !ok {
		_, _ = s.ChannelMessageSend(m.ChannelID,
			fmt.Sprintf("Nie ma takiego przedmiotu. Listę pokazuje `%sshop`.", prefix))
		return
	}

	user, err := ensureUser(m.Author.ID)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się zrealizować zakupu, spróbuj ponownie za chwilę.")
		return
	}
	if item.Unique && ItemCount(user.ITEMS, item.ID) > 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID,
			fmt.Sprintf("%s %s już posiadasz — ten przedmiot kupuje się tylko raz.", item.Emoji, item.Name))
		return
	}

	// Zakup atomowy: baza odejmuje monety i dopisuje przedmiot tylko,
	// gdy saldo wystarcza (a dla przedmiotów stałych — gdy ich jeszcze
	// nie ma), więc równoległe zakupy nie zejdą poniżej zera ani nie
	// zdublują przedmiotu stałego.
	res, err := r.Table("Economies").
		Filter(func(row r.Term) r.Term {
			condition := row.Field("id").Eq(m.Author.ID).
				And(row.Field("COIN").Default(0).Ge(item.Price))
			if item.Unique {
				condition = condition.And(itemCountTerm(row, item.ID).Eq(0))
			}
			return condition
		}).
		Update(map[string]interface{}{
			"COIN": r.Row.Field("COIN").Default(0).Sub(item.Price),
			"ITEMS": itemsTerm(r.Row).Merge(map[string]interface{}{
				item.ID: itemCountTerm(r.Row, item.ID).Add(1),
			}),
		}).
		RunWrite(database.Session)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się zrealizować zakupu, spróbuj ponownie za chwilę.")
		return
	}
	if res.Replaced == 0 {
		// Odświeżamy saldo, żeby komunikat pokazywał aktualny brak.
		if fresh, err := getUser(m.Author.ID); err == nil {
			user = fresh
		}
		if item.Unique && ItemCount(user.ITEMS, item.ID) > 0 {
			_, _ = s.ChannelMessageSend(m.ChannelID,
				fmt.Sprintf("%s %s już posiadasz — ten przedmiot kupuje się tylko raz.", item.Emoji, item.Name))
			return
		}
		_, _ = s.ChannelMessageSend(m.ChannelID,
			fmt.Sprintf("Za mało monet: %s kosztuje %d, masz %d, brakuje Ci %d. Zarobisz komendą `%swork`.",
				item.Name, item.Price, user.COIN, item.Price-user.COIN, prefix))
		return
	}

	_, _ = s.ChannelMessageSend(m.ChannelID,
		fmt.Sprintf("✅ Kupiono: %s %s za %d monet. Nowe saldo: %d monet. Ekwipunek: `%sinventory`.",
			item.Emoji, item.Name, item.Price, user.COIN-item.Price, prefix))
}

// Inventory pokazuje ekwipunek użytkownika (alias: .inv).
func Inventory(s *discordgo.Session, m *discordgo.MessageCreate, prefix string) {
	user, err := ensureUser(m.Author.ID)
	if err != nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Nie udało się pobrać ekwipunku, spróbuj ponownie za chwilę.")
		return
	}

	lines := []string{}
	for _, item := range ShopCatalog {
		if count := ItemCount(user.ITEMS, item.ID); count > 0 {
			lines = append(lines, fmt.Sprintf("%s %s × %d", item.Emoji, item.Name, count))
		}
	}
	if len(lines) == 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID,
			fmt.Sprintf("Twój ekwipunek jest pusty. Zajrzyj do `%sshop`.", prefix))
		return
	}
	_, _ = s.ChannelMessageSend(m.ChannelID, "🎒 Ekwipunek:\n"+strings.Join(lines, "\n"))
}
