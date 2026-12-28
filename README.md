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
| `DISCORD_CLIENT_ID` | Client ID aplikacji Discord (panel webowy, opcjonalnie) |
| `DISCORD_CLIENT_SECRET` | Client Secret aplikacji Discord (panel webowy, tylko w `.env`) |
| `DISCORD_REDIRECT_URL` | pełny adres callbacku panelu, np. `http://localhost:7070/callback` |
| `WEB_SECURE_COOKIE` | `true` tylko, gdy panel działa po HTTPS |

Pliku `.env` nie commituj — jest w `.gitignore`.

## Panel webowy

Panel działa pod adresem serwera HTTP bota (port `WEB_PORT`).
Umożliwia logowanie przez Discord OAuth2, podgląd serwerów, którymi
zarządzasz i na których jest bot, oraz zmianę prefixu serwera
(zapis do tej samej tabeli ustawień co komenda `.prefix`).

Jak włączyć:

1. Ustaw `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`
   i `DISCORD_REDIRECT_URL` w `.env`. Client ID i Secret znajdziesz
   w Discord Developer Portal przy tej samej aplikacji co token bota.
2. W portalu (OAuth2 > Redirects) dodaj dokładnie ten sam adres,
   który podałeś w `DISCORD_REDIRECT_URL`, np.
   `http://localhost:7070/callback`.
3. Zrestartuj bota i otwórz stronę główną panelu — pojawi się
   przycisk „Zaloguj przez Discord”.

Gdy zmienne OAuth nie są ustawione, panel działa jak dotąd,
a strona główna pokazuje komunikat o braku konfiguracji logowania.

Uwagi: sesje panelu są trzymane w pamięci bota, więc restart bota
wylogowuje użytkowników. Sekretu aplikacji nie wpisuj nigdzie poza
`.env`.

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

Workflow [CI](https://github.com/Edward-Developers/EdwardBot_LITE/actions/workflows/ci.yml)
uruchamia się przy pushach i pull requestach na gałęzie `dev`, `fix/**`
i `chore/**`. Sprawdza kolejno: formatowanie (`gofmt -l .`), `go vet ./...`,
budowanie (`go build ./...`) i testy (`go test ./...`). Wyniki przebiegów
widać w zakładce
[Actions](https://github.com/Edward-Developers/EdwardBot_LITE/actions).
