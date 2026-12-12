package information

import (
	"github.com/bwmarrin/discordgo"
)

func Help(s *discordgo.Session, m *discordgo.MessageCreate, prefix string) {
	fields := []*discordgo.MessageEmbedField{
		{Name: prefix + "ping", Value: "Sprawdza, czy bot działa", Inline: true},
		{Name: prefix + "help", Value: "Pokazuje tę listę komend", Inline: true},
		{Name: prefix + "bank / " + prefix + "balance", Value: "Pokazuje saldo ekonomii", Inline: true},
		{Name: prefix + "work", Value: "Praca za monety (cooldown 1 h)", Inline: true},
		{Name: prefix + "shop", Value: "Sklep z przedmiotami", Inline: true},
		{Name: prefix + "buy <przedmiot>", Value: "Kupuje przedmiot ze sklepu", Inline: true},
		{Name: prefix + "inventory / " + prefix + "inv", Value: "Pokazuje Twój ekwipunek", Inline: true},
		{Name: prefix + "pay <@użytkownik> <kwota>", Value: "Przelewa monety innemu użytkownikowi", Inline: true},
		{Name: prefix + "top", Value: "Ranking 10 najbogatszych", Inline: true},
		{Name: prefix + "play <zapytanie>", Value: "Odtwarza utwór z YouTube", Inline: true},
		{Name: prefix + "stop", Value: "Zatrzymuje muzykę i wychodzi z kanału", Inline: true},
		{Name: prefix + "prefix <nowy>", Value: "Zmienia prefix komend (wymaga Zarządzania serwerem)", Inline: true},
	}
	embed := &discordgo.MessageEmbed{
		Type:        "rich",
		Title:       "Komendy EdwardBot LITE",
		Description: "Aktualny prefix: `" + prefix + "`",
		Fields:      fields,
	}
	_, err := s.ChannelMessageSendEmbed(m.ChannelID, embed)
	if err != nil {
		return
	}
}
