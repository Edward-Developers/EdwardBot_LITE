# EdwardBot-LITE

[![CI](https://github.com/Edward-Developers/EdwardBot_LITE/actions/workflows/ci.yml/badge.svg?branch=dev)](https://github.com/Edward-Developers/EdwardBot_LITE/actions/workflows/ci.yml)

Lekka, eksperymentalna wersja bota Discord Edward, napisana w Go
(biblioteka discordgo), z muzyką przez Lavalink i bazą RethinkDB.

Działa m.in.: `.ping`, `.help`, ekonomia ze sklepem (patrz niżej),
odtwarzanie muzyki `.play <zapytanie>` / `.stop` oraz zmiana prefixu
`.prefix <nowy>` (wymaga uprawnienia Zarządzanie serwerem).

## Ekonomia i sklep

- `.bank` / `.balance` — saldo monet
- `.work` — praca za 10–69 monet, cooldown 1 h
- `.shop` — katalog sklepu z cenami i Twoim saldem
- `.buy <przedmiot>` — zakup, np. `.buy kawa`
- `.inventory` / `.inv` — Twój ekwipunek
- `.pay <@użytkownik> <kwota>` — przelew monet innemu użytkownikowi
- `.top` — ranking 10 najbogatszych

Przedmioty (katalog i ceny: `commands/economy/catalog.go`):

| Przedmiot | Cena | Działanie |
| --- | --- | --- |
| ☕ Kawa | 100 | jednorazowy bonus +200% bazowej wypłaty przy następnym `.work`, zużywana automatycznie, może się stackować |
| 💻 Laptop | 1000 | stały bonus +25% bazowej wypłaty do każdego `.work`, kupowany raz |
| 🎤 Złoty mikrofon | 5000 | przedmiot prestiżowy, znaczek 🎤 w `.top`, kupowany raz |

Bonusy laptopa i kawy liczą się od bazowej wypłaty `.work`
i dodają się do siebie.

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

## CI

GitHub Actions (`.github/workflows/ci.yml`) sprawdza kod przy pushach
i pull requestach na gałęzie `dev`, `fix/**` i `chore/**`:

- formatowanie `gofmt` (przy błędzie uruchom lokalnie `gofmt -w .`),
- `go vet ./...` — składnia i typowe błędy,
- `go build ./...` — budowanie projektu,
- `go test ./...` — testy.

Wyniki przebiegów widać w zakładce
[Actions](https://github.com/Edward-Developers/EdwardBot_LITE/actions).
