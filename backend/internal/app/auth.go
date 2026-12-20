package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "para_session"
	sessionTTL    = 60 * 24 * time.Hour
)

// User — вошедший пользователь.
type User struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
}

// Membership — группа пользователя и его роль в ней.
type Membership struct {
	GroupID int64  `json:"group_id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
}

type ctxKey int

const (
	userKey ctxKey = iota
	roleKey
)

func userFrom(ctx context.Context) User   { return ctx.Value(userKey).(User) }
func roleFrom(ctx context.Context) string { return ctx.Value(roleKey).(string) }

var loginRe = regexp.MustCompile(`^[a-z0-9_.-]{3,32}$`)

type credentials struct {
	Login    string `json:"login"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

func newToken() (string, []byte) {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(token))
	return token, h[:]
}

func (a *App) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, hash := newToken()
	expires := time.Now().Add(sessionTTL)
	if _, err := a.db.Exec(r.Context(),
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`,
		hash, userID, expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: a.cfg.SecureCookie,
	})
	return nil
}

func (a *App) register(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	c.Login = strings.ToLower(strings.TrimSpace(c.Login))
	c.Name = strings.TrimSpace(c.Name)
	switch {
	case !loginRe.MatchString(c.Login):
		httpError(w, http.StatusBadRequest, "логин: 3–32 символа, латиница, цифры, точка, дефис или подчёркивание")
		return
	case c.Name == "" || utf8.RuneCountInString(c.Name) > 80:
		httpError(w, http.StatusBadRequest, "укажите имя (до 80 символов)")
		return
	case utf8.RuneCountInString(c.Password) < 8 || len(c.Password) > 72:
		httpError(w, http.StatusBadRequest, "пароль: от 8 символов")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
	if err != nil {
		serverError(w, r, err)
		return
	}
	var u User
	err = a.db.QueryRow(r.Context(),
		`INSERT INTO users (login, name, password_hash) VALUES ($1, $2, $3) RETURNING id, login, name`,
		c.Login, c.Name, string(hash)).Scan(&u.ID, &u.Login, &u.Name)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		httpError(w, http.StatusConflict, "такой логин уже занят")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	if err := a.startSession(w, r, u.ID); err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": u, "groups": []Membership{}})
}

// dummyHash нужен, чтобы вход с несуществующим логином занимал столько же
// времени, сколько вход с неверным паролем.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	var u User
	var hash string
	err := a.db.QueryRow(r.Context(),
		`SELECT id, login, name, password_hash FROM users WHERE login = $1`,
		strings.ToLower(strings.TrimSpace(c.Login))).Scan(&u.ID, &u.Login, &u.Name, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(c.Password))
		httpError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(c.Password)) != nil {
		httpError(w, http.StatusUnauthorized, "неверный логин или пароль")
		return
	}
	if err := a.startSession(w, r, u.ID); err != nil {
		serverError(w, r, err)
		return
	}
	groups, err := a.memberships(r.Context(), u.ID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": u, "groups": groups})
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		h := sha256.Sum256([]byte(c.Value))
		if _, err := a.db.Exec(r.Context(), `DELETE FROM sessions WHERE token_hash = $1`, h[:]); err != nil {
			serverError(w, r, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: a.cfg.SecureCookie})
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	groups, err := a.memberships(r.Context(), u.ID)
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": u, "groups": groups})
}

func (a *App) memberships(ctx context.Context, userID int64) ([]Membership, error) {
	rows, err := a.db.Query(ctx, `
		SELECT g.id, g.name, m.role FROM members m JOIN groups g ON g.id = m.group_id
		WHERE m.user_id = $1 ORDER BY m.joined_at`, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Membership, error) {
		var m Membership
		err := row.Scan(&m.GroupID, &m.Name, &m.Role)
		return m, err
	})
}

// auth пропускает запрос дальше, только если cookie сессии действительна.
func (a *App) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			httpError(w, http.StatusUnauthorized, "нужно войти")
			return
		}
		h := sha256.Sum256([]byte(c.Value))
		var u User
		err = a.db.QueryRow(r.Context(), `
			SELECT u.id, u.login, u.name FROM sessions s JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = $1 AND s.expires_at > now()`, h[:]).Scan(&u.ID, &u.Login, &u.Name)
		if errors.Is(err, pgx.ErrNoRows) {
			httpError(w, http.StatusUnauthorized, "сессия истекла, войдите снова")
			return
		}
		if err != nil {
			serverError(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
	}
}

// member требует, чтобы пользователь состоял в группе из пути запроса.
func (a *App) member(next http.HandlerFunc) http.HandlerFunc {
	return a.auth(func(w http.ResponseWriter, r *http.Request) {
		gid, ok := pathID(r, "gid")
		if !ok {
			httpError(w, http.StatusNotFound, "группа не найдена")
			return
		}
		var role string
		err := a.db.QueryRow(r.Context(),
			`SELECT role FROM members WHERE group_id = $1 AND user_id = $2`,
			gid, userFrom(r.Context()).ID).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			httpError(w, http.StatusForbidden, "вы не состоите в этой группе")
			return
		}
		if err != nil {
			serverError(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), roleKey, role)))
	})
}

// starosta пропускает только старосту группы.
func (a *App) starosta(next http.HandlerFunc) http.HandlerFunc {
	return a.member(func(w http.ResponseWriter, r *http.Request) {
		if roleFrom(r.Context()) != "starosta" {
			httpError(w, http.StatusForbidden, "это может сделать только староста")
			return
		}
		next(w, r)
	})
}
