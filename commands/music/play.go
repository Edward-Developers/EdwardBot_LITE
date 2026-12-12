package music

import (
	"EdwardBot_LITE/modules"
	"context"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/disgolink/v3/disgolink"
	"github.com/disgoorg/disgolink/v3/lavalink"
	"github.com/disgoorg/snowflake/v2"
)

func Play(s *discordgo.Session, m *discordgo.MessageCreate, args []string) {
	if len(args) == 0 {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Użycie: play <nazwa utworu albo link>")
		return
	}
	if modules.Lavalink == nil || modules.Lavalink.BestNode() == nil {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Lavalink jest niedostępny, muzyka chwilowo nie działa.")
		return
	}

	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		return
	}

	var voiceChannelID string
	for _, vs := range guild.VoiceStates {
		if vs.UserID == m.Author.ID {
			voiceChannelID = vs.ChannelID
			break
		}
	}

	if voiceChannelID == "" {
		_, _ = s.ChannelMessageSend(m.ChannelID, "Join a voice channel first!")
		return
	}

	err = s.ChannelVoiceJoinManual(m.GuildID, voiceChannelID, false, true)
	if err != nil {
		return
	}

	guildIDNode, _ := snowflake.Parse(m.GuildID)
	player := modules.Lavalink.Player(guildIDNode)

	query := strings.Join(args, " ")
	if !strings.HasPrefix(query, "http://") && !strings.HasPrefix(query, "https://") {
		query = "ytsearch:" + query
	}

	modules.Lavalink.BestNode().LoadTracksHandler(context.TODO(), query, disgolink.NewResultHandler(
		func(track lavalink.Track) {
			err := player.Update(context.TODO(), lavalink.WithTrack(track))
			if err == nil {
				_, _ = s.ChannelMessageSend(m.ChannelID, "Playing: "+track.Info.Title)
			}
		},
		func(playlist lavalink.Playlist) {
			if len(playlist.Tracks) == 0 {
				_, _ = s.ChannelMessageSend(m.ChannelID, "Playlista jest pusta.")
				return
			}
			err := player.Update(context.TODO(), lavalink.WithTrack(playlist.Tracks[0]))
			if err == nil {
				_, _ = s.ChannelMessageSend(m.ChannelID, "Playing: "+playlist.Tracks[0].Info.Title)
			}
		},
		func(tracks []lavalink.Track) {
			if len(tracks) == 0 {
				_, _ = s.ChannelMessageSend(m.ChannelID, "Nic nie znaleziono.")
				return
			}
			err := player.Update(context.TODO(), lavalink.WithTrack(tracks[0]))
			if err == nil {
				_, _ = s.ChannelMessageSend(m.ChannelID, "Playing: "+tracks[0].Info.Title)
			}
		},
		func() {
			_, _ = s.ChannelMessageSend(m.ChannelID, "Nic nie znaleziono.")
		},
		func(err error) {
			_, _ = s.ChannelMessageSend(m.ChannelID, "Błąd ładowania utworu.")
		},
	))
}
