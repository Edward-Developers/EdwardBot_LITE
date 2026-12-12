package music

import (
	"EdwardBot_LITE/modules"
	"context"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"
)

func Stop(s *discordgo.Session, m *discordgo.MessageCreate) {
	if modules.Lavalink == nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Lavalink jest niedostępny, muzyka chwilowo nie działa.")
		return
	}
	guildIDNode, _ := snowflake.Parse(m.GuildID)
	player := modules.Lavalink.Player(guildIDNode)

	err := player.Destroy(context.TODO())
	if err != nil {
		return
	}

	err = s.ChannelVoiceJoinManual(m.GuildID, "", false, false)
	if err != nil {
		return
	}

	_, err = s.ChannelMessageSend(m.ChannelID, "Stopped playing and left the channel.")
	if err != nil {
		return
	}
}
