# EdwardBot-LITE

Lekka, eksperymentalna wersja bota Discord Edward, napisana w Go
(biblioteka discordgo), z muzyką przez Lavalink i bazą RethinkDB.

Działa m.in.: `.ping`, `.help`, ekonomia `.bank` / `.work` (cooldown 1 h),
odtwarzanie muzyki `.play <zapytanie>` / `.stop` oraz zmiana prefixu
`.prefix <nowy>` (wymaga uprawnienia Zarządzanie serwerem).
Komenda `.shop` jest jeszcze zaślepką.

## Wymagania

- Go 1.25 lub nowszy
- RethinkDB
- serwer Lavalink (do komend muzycznych)
- aplikacja bota w Discord Developer Portal z włączoną intencją
  **Message Content** (Bot > Privileged Gateway Intents) — bez niej
  komendy prefiksowe nie widzą treści wiadomości

## Konfiguracja

Skopiuj `.env.example` do `.env` i uzupełnij wartości:

| Zmienna | Opis |
| --- | --- |
| `TOKEN` | token bota Discord |
| `RETHINKDB_HOST` | adres serwera RethinkDB |
| `RETHINKDB_NAME` | nazwa bazy danych |
| `RETHINKDB_USERNAME` | użytkownik RethinkDB |
| `RETHINKDB_PASSWORD` | hasło RethinkDB |
| `LAVALINK_ADDRESS` | adres węzła Lavalink w formacie `host:port` |
| `LAVALINK_PASSWORD` | hasło węzła Lavalink |
| `LAVALINK_SECURE` | `true` tylko dla połączenia przez TLS |
| `WEB_PORT` | port prostego serwera HTTP (domyślnie 7070) |

Pliku `.env` nie commituj — jest w `.gitignore`.

## Uruchomienie

```bash
go run .
```

albo zbuduj binarkę:

```bash
go build -o EdwardBot_LITE .
./EdwardBot_LITE
```
