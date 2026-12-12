package config

import "os"
import _ "github.com/joho/godotenv/autoload"

func getenvDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

var Token = os.Getenv("TOKEN")
var Address = os.Getenv("RETHINKDB_HOST")
var Database = os.Getenv("RETHINKDB_NAME")
var Username = os.Getenv("RETHINKDB_USERNAME")
var Password = os.Getenv("RETHINKDB_PASSWORD")

// Lavalink: adres w formacie host:port, np. 127.0.0.1:2333
var LavalinkAddress = os.Getenv("LAVALINK_ADDRESS")
var LavalinkPassword = os.Getenv("LAVALINK_PASSWORD")
var LavalinkSecure = os.Getenv("LAVALINK_SECURE") == "true"

// Port prostego serwera HTTP (webpage)
var WebPort = getenvDefault("WEB_PORT", "7070")
