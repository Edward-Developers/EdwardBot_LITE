package modules

import (
	"EdwardBot_LITE/config"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/disgolink/v3/disgolink"
	"github.com/disgoorg/disgolink/v3/lavalink"
	"github.com/disgoorg/snowflake/v2"
	"golang.org/x/net/context"
	"strconv"
)

var Lavalink disgolink.Client

func LavalinkModule(s *discordgo.State) disgolink.Client {
	parseInt, _ := strconv.ParseInt(s.User.ID, 10, 64)
	var userID = snowflake.ID(parseInt)

	lavalinkClient := disgolink.New(userID,
		disgolink.WithListenerFunc(func(p disgolink.Player, event lavalink.Event) {
			fmt.Printf("EVENT: %T\n", event)
		}),
	)

	if config.LavalinkAddress == "" {
		fmt.Println("LAVALINK_ADDRESS nie jest ustawiony, pomijam połączenie z Lavalink")
		return nil
	}

	_, err := lavalinkClient.AddNode(context.TODO(), disgolink.NodeConfig{
		Name:     "main",
		Address:  config.LavalinkAddress,
		Password: config.LavalinkPassword,
		Secure:   config.LavalinkSecure,
	})
	if err != nil {
		fmt.Println("błąd połączenia z Lavalink:", err)
		return nil
	}
	return lavalinkClient
}
