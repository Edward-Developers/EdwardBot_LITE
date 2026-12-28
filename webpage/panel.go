package webpage

import (
	"EdwardBot_LITE/config"
	"EdwardBot_LITE/database"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	rethinkdb "gopkg.in/rethinkdb/rethinkdb-go.v6"
)

// Panel webowy z logowaniem przez Discord OAuth2. Sesje żyją tylko
// w pamięci bota — restart bota wylogowuje wszystkich użytkowników.

const sessionCookieName = "panel_session"
const sessionLifetime = 7 * 24 * time.Hour

type panelSession struct {
	UserID      string
	Username    string
	AccessToken string
	ExpiresAt   time.Time
}

var (
	sessionsMu sync.Mutex
	sessions   = map[string]*panelSession{}
	statesMu   sync.Mutex
	states     = map[string]time.Time{}
)

func randomID() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func cleanupSessionsLocked(now time.Time) {
	for id, session := range sessions {
		if now.After(session.ExpiresAt) {
			delete(sessions, id)
		}
	}
}

func cleanupStatesLocked(now time.Time) {
	for state, created := range states {
		if now.Sub(created) > 10*time.Minute {
			delete(states, state)
		}
	}
}

func currentSession(r *http.Request) *panelSession {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return nil
	}
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	session, ok := sessions[cookie.Value]
	if !ok {
		return nil
	}
	if time.Now().After(session.ExpiresAt) {
		delete(sessions, cookie.Value)
		return nil
	}
	return session
}

func setSessionCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   config.WebSecureCookie,
		MaxAge:   int(sessionLifetime / time.Second),
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   config.WebSecureCookie,
		MaxAge:   -1,
	})
}

var pageTemplate = template.Must(template.New("panel").Parse(`<!DOCTYPE html>
<html lang="pl">
<head>
<meta charset="utf-8">
<title>{{.Title}} — EdwardBot LITE</title>
</head>
<body>
<h1>EdwardBot LITE — panel</h1>
{{if .Username}}<p>Zalogowano jako <strong>{{.Username}}</strong> · <a href="/guilds">Moje serwery</a> · <a href="/logout">Wyloguj</a></p>{{end}}
{{.Body}}
</body>
</html>`))

type pageData struct {
	Title    string
	Username string
	Body     template.HTML
}

func renderPage(w http.ResponseWriter, session *panelSession, title string, body string) {
	username := ""
	if session != nil {
		username = session.Username
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err := pageTemplate.Execute(w, pageData{Title: title, Username: username, Body: template.HTML(body)})
	if err != nil {
		fmt.Println("błąd renderowania panelu:", err)
	}
}

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	session := currentSession(r)
	var body strings.Builder
	if session != nil {
		body.WriteString(`<p><a href="/guilds">Przejdź do listy serwerów</a></p>`)
	} else if config.OAuthConfigured() {
		body.WriteString(`<p><a href="/login">Zaloguj przez Discord</a></p>`)
	} else {
		body.WriteString(`<p>Logowanie do panelu nie jest skonfigurowane. Ustaw DISCORD_CLIENT_ID, DISCORD_CLIENT_SECRET i DISCORD_REDIRECT_URL w pliku .env (zobacz README).</p>`)
	}
	renderPage(w, session, "Strona główna", body.String())
}

func login(w http.ResponseWriter, r *http.Request) {
	if !config.OAuthConfigured() {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	state, err := randomID()
	if err != nil {
		http.Error(w, "Błąd serwera", http.StatusInternalServerError)
		return
	}
	statesMu.Lock()
	cleanupStatesLocked(time.Now())
	states[state] = time.Now()
	statesMu.Unlock()

	params := url.Values{}
	params.Set("client_id", config.DiscordClientID)
	params.Set("redirect_uri", config.DiscordRedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", "identify guilds")
	params.Set("state", state)
	http.Redirect(w, r, "https://discord.com/oauth2/authorize?"+params.Encode(), http.StatusSeeOther)
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
}

type discordUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type discordGuild struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Permissions int64  `json:"-"`
}

// Permissions w API Discorda bywa zwracane jako liczba albo napis,
// dlatego dekodujemy je ręcznie.
func (g *discordGuild) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID          string          `json:"id"`
		Name        string          `json:"name"`
		Permissions json.RawMessage `json:"permissions"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	g.ID = raw.ID
	g.Name = raw.Name
	text := strings.Trim(string(raw.Permissions), `"`)
	if text != "" && text != "null" {
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return err
		}
		g.Permissions = value
	}
	return nil
}

func discordAPI(accessToken, path string, out interface{}) error {
	req, err := http.NewRequest(http.MethodGet, "https://discord.com/api"+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Discord API: status %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func callback(w http.ResponseWriter, r *http.Request) {
	if !config.OAuthConfigured() {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	statesMu.Lock()
	_, stateOK := states[state]
	if stateOK {
		delete(states, state)
	}
	statesMu.Unlock()
	if !stateOK || code == "" {
		http.Error(w, "Nieprawidłowy parametr state albo brak kodu logowania.", http.StatusBadRequest)
		return
	}

	form := url.Values{}
	form.Set("client_id", config.DiscordClientID)
	form.Set("client_secret", config.DiscordClientSecret)
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", config.DiscordRedirectURL)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.PostForm("https://discord.com/api/oauth2/token", form)
	if err != nil {
		http.Error(w, "Nie udało się połączyć z Discordem.", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	var token tokenResponse
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&token) != nil || token.AccessToken == "" {
		http.Error(w, "Logowanie przez Discord nie powiodło się.", http.StatusBadGateway)
		return
	}

	var user discordUser
	if err := discordAPI(token.AccessToken, "/users/@me", &user); err != nil {
		http.Error(w, "Nie udało się pobrać danych użytkownika z Discorda.", http.StatusBadGateway)
		return
	}

	id, err := randomID()
	if err != nil {
		http.Error(w, "Błąd serwera", http.StatusInternalServerError)
		return
	}
	sessionsMu.Lock()
	cleanupSessionsLocked(time.Now())
	sessions[id] = &panelSession{
		UserID:      user.ID,
		Username:    user.Username,
		AccessToken: token.AccessToken,
		ExpiresAt:   time.Now().Add(sessionLifetime),
	}
	sessionsMu.Unlock()
	setSessionCookie(w, id)
	http.Redirect(w, r, "/guilds", http.StatusSeeOther)
}

func logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		sessionsMu.Lock()
		delete(sessions, cookie.Value)
		sessionsMu.Unlock()
	}
	clearSessionCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type panelGuild struct {
	ID          string
	Name        string
	MemberCount int
}

// manageableGuilds zwraca serwery, na których użytkownik ma uprawnienie
// Zarządzanie serwerem i na których jest bot.
func manageableGuilds(dg *discordgo.Session, session *panelSession) ([]panelGuild, error) {
	var userGuilds []discordGuild
	if err := discordAPI(session.AccessToken, "/users/@me/guilds", &userGuilds); err != nil {
		return nil, err
	}
	var result []panelGuild
	for _, guild := range userGuilds {
		if guild.Permissions&discordgo.PermissionManageGuild == 0 {
			continue
		}
		botGuild, err := dg.State.Guild(guild.ID)
		if err != nil {
			continue
		}
		result = append(result, panelGuild{ID: guild.ID, Name: botGuild.Name, MemberCount: botGuild.MemberCount})
	}
	return result, nil
}

func guildsPage(dg *discordgo.Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := currentSession(r)
		if session == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		guilds, err := manageableGuilds(dg, session)
		if err != nil {
			http.Error(w, "Nie udało się pobrać listy serwerów z Discorda.", http.StatusBadGateway)
			return
		}
		var body strings.Builder
		body.WriteString("<h2>Moje serwery</h2>")
		if len(guilds) == 0 {
			body.WriteString("<p>Brak serwerów, którymi możesz zarządzać i na których jest bot.</p>")
		}
		body.WriteString("<ul>")
		for _, guild := range guilds {
			fmt.Fprintf(&body, `<li><a href="/guild?id=%s">%s</a> (%d członków)</li>`,
				url.QueryEscape(guild.ID), template.HTMLEscapeString(guild.Name), guild.MemberCount)
		}
		body.WriteString("</ul>")
		renderPage(w, session, "Moje serwery", body.String())
	}
}

// guildPrefix odczytuje prefix serwera z tabeli Settings, tak jak
// handler wiadomości: brak wiersza tworzy ustawienia domyślne.
func guildPrefix(guildID string) string {
	prefix := "."
	cursor, err := rethinkdb.Table("Settings").Get(guildID).Run(database.Session)
	if err != nil {
		return prefix
	}
	defer cursor.Close()
	var row interface{}
	if err := cursor.One(&row); err != nil {
		if errors.Is(err, rethinkdb.ErrEmptyResult) {
			database.EnsureSettings(guildID, database.Session)
		}
		return prefix
	}
	if data, ok := row.(map[string]interface{}); ok {
		if value, ok := data["PREFIX"].(string); ok && value != "" {
			prefix = value
		}
	}
	return prefix
}

func guildPage(dg *discordgo.Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := currentSession(r)
		if session == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		guildID := r.URL.Query().Get("id")
		guilds, err := manageableGuilds(dg, session)
		if err != nil {
			http.Error(w, "Nie udało się pobrać listy serwerów z Discorda.", http.StatusBadGateway)
			return
		}
		var found *panelGuild
		for i := range guilds {
			if guilds[i].ID == guildID {
				found = &guilds[i]
				break
			}
		}
		if found == nil {
			http.NotFound(w, r)
			return
		}

		message := ""
		if r.Method == http.MethodPost {
			newPrefix := r.FormValue("prefix")
			if len(newPrefix) < 1 || len(newPrefix) > 5 {
				message = "Prefix musi mieć od 1 do 5 znaków."
			} else {
				database.EnsureSettings(guildID, database.Session)
				err := rethinkdb.Table("Settings").Get(guildID).Update(map[string]interface{}{
					"PREFIX": newPrefix,
				}).Exec(database.Session)
				if err != nil {
					message = "Nie udało się zapisać nowego prefixu."
				} else {
					message = "Zapisano nowy prefix."
				}
			}
		}

		prefix := guildPrefix(guildID)
		var body strings.Builder
		fmt.Fprintf(&body, "<h2>%s</h2>", template.HTMLEscapeString(found.Name))
		fmt.Fprintf(&body, "<p>Członkowie: %d</p>", found.MemberCount)
		fmt.Fprintf(&body, "<p>Aktualny prefix: <code>%s</code></p>", template.HTMLEscapeString(prefix))
		fmt.Fprintf(&body, "<p>Wersja bota: %s</p>", template.HTMLEscapeString(config.Version))
		if message != "" {
			fmt.Fprintf(&body, "<p><strong>%s</strong></p>", template.HTMLEscapeString(message))
		}
		fmt.Fprintf(&body, `<form method="post" action="/guild?id=%s"><label>Nowy prefix: <input type="text" name="prefix" value="%s" maxlength="5"></label> <button type="submit">Zapisz</button></form>`,
			url.QueryEscape(guildID), template.HTMLEscapeString(prefix))
		body.WriteString(`<p><a href="/guilds">Wróć do listy serwerów</a></p>`)
		renderPage(w, session, found.Name, body.String())
	}
}
