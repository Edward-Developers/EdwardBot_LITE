package main

import (
	"EdwardBot_LITE/config"
	"EdwardBot_LITE/database"
	"EdwardBot_LITE/events"
	"EdwardBot_LITE/modules"
	"EdwardBot_LITE/processes"
	"EdwardBot_LITE/webpage"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"
)

func main() {
	if err := config.Validate(); err != nil {
		log.Fatalln("konfiguracja:", err)
	}

	var Connect = database.Connect()
	database.Session = Connect
	database.CreateTables(Connect)

	dg, err := discordgo.New("Bot " + config.Token)
	if err != nil {
		log.Fatalln("error creating Discord session,", err)
	}

	dg.AddHandler(events.GuildCreate)
	dg.AddHandler(events.GuildDelete)
	dg.AddHandler(events.MessageCreate)
	dg.AddHandler(events.MessageDelete)
	dg.AddHandler(events.Ready)

	dg.AddHandler(func(s *discordgo.Session, v *discordgo.VoiceServerUpdate) {
		if modules.Lavalink == nil {
			return
		}
		guildID, _ := snowflake.Parse(v.GuildID)
		modules.Lavalink.OnVoiceServerUpdate(context.TODO(), guildID, v.Token, v.Endpoint)
	})

	dg.AddHandler(func(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
		if modules.Lavalink == nil || s.State.User == nil || v.UserID != s.State.User.ID {
			return
		}
		guildID, _ := snowflake.Parse(v.GuildID)
		var channelID *snowflake.ID
		if v.ChannelID != "" {
			parsed, _ := snowflake.Parse(v.ChannelID)
			channelID = &parsed
		}
		modules.Lavalink.OnVoiceStateUpdate(context.TODO(), guildID, channelID, v.SessionID)
	})

	// IntentsMessageContent trzeba też włączyć w Discord Developer Portal
	// (Bot > Privileged Gateway Intents), inaczej treść wiadomości będzie pusta.
	dg.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsGuildVoiceStates | discordgo.IntentsMessageContent

	err = dg.Open()
	if err != nil {
		log.Fatalln("error opening connection,", err)
	}

	go processes.Giveaway(dg)

	var lava = modules.LavalinkModule(dg.State)
	modules.Lavalink = lava

	// Serwer HTTP działa w tle, żeby główny wątek mógł czekać na sygnał.
	server := webpage.Start(dg)

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	fmt.Println("Zamykanie...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		fmt.Println("błąd zamykania serwera HTTP:", err)
	}
	if err := dg.Close(); err != nil {
		fmt.Println("błąd zamykania sesji Discord:", err)
	}
}
