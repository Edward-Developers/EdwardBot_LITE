package config

import (
	"fmt"
	"os"
	"strings"

	_ "github.com/joho/godotenv/autoload"
)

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

// Validate sprawdza wymagane zmienne środowiskowe przed startem bota,
// żeby brak konfiguracji kończył się czytelnym komunikatem, a nie błędem
// połączenia w losowym miejscu.
func Validate() error {
	var missing []string
	if Token == "" {
		missing = append(missing, "TOKEN")
	}
	if Address == "" {
		missing = append(missing, "RETHINKDB_HOST")
	}
	if Database == "" {
		missing = append(missing, "RETHINKDB_NAME")
	}
	if Username == "" {
		missing = append(missing, "RETHINKDB_USERNAME")
	}
	if len(missing) > 0 {
		return fmt.Errorf("brak wymaganych zmiennych środowiskowych: %s (zobacz .env.example)", strings.Join(missing, ", "))
	}
	return nil
}
