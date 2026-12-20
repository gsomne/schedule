package app

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Алфавит кода приглашения без похожих символов (0/O, 1/I/L).
const inviteAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func newInviteCode() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	out := make([]byte, 0, 9)
	for i, v := range b {
		if i == 4 {
			out = append(out, '-')
		}
		out = append(out, inviteAlphabet[int(v)%len(inviteAlphabet)])
	}
	return string(out)
}

func normalizeInvite(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	if len(s) == 8 && !strings.Contains(s, "-") {
		s = s[:4] + "-" + s[4:]
	}
	return s
}

type groupInput struct {
	Name      string `json:"name"`
	TermStart string `json:"term_start"`
}

func (in *groupInput) validate() string {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 60 {
		return "укажите название группы (до 60 символов)"
	}
	if _, err := time.Parse(time.DateOnly, in.TermStart); err != nil {
		return "дата начала семестра в формате ГГГГ-ММ-ДД"
	}
	return ""
}

func (a *App) createGroup(w http.ResponseWriter, r *http.Request) {
	var in groupInput
	if !readJSON(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	u := userFrom(r.Context())
	var m Membership
	err := pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
		var gid int64
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO groups (name, term_start, invite_code, version)
			VALUES ($1, $2::date, $3, 1) RETURNING id`,
			in.Name, in.TermStart, newInviteCode()).Scan(&gid); err != nil {
			return err
		}
		m = Membership{GroupID: gid, Name: in.Name, Role: "starosta"}
		_, err := tx.Exec(r.Context(),
			`INSERT INTO members (group_id, user_id, role, seq) VALUES ($1, $2, 'starosta', 1)`, gid, u.ID)
		return err
	})
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (a *App) joinGroup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	var m Membership
	err := a.db.QueryRow(r.Context(), `SELECT id, name FROM groups WHERE invite_code = $1`,
		normalizeInvite(in.Code)).Scan(&m.GroupID, &m.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		httpError(w, http.StatusNotFound, "группа с таким кодом не найдена")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	u := userFrom(r.Context())
	m.Role = "student"
	err = a.writeTx(r.Context(), m.GroupID, func(tx pgx.Tx, seq int64) error {
		_, err := tx.Exec(r.Context(),
			`INSERT INTO members (group_id, user_id, role, seq) VALUES ($1, $2, 'student', $3)`, m.GroupID, u.ID, seq)
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		httpError(w, http.StatusConflict, "вы уже состоите в этой группе")
		return
	}
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (a *App) updateGroup(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	var in groupInput
	if !readJSON(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, _ int64) error {
		_, err := tx.Exec(r.Context(),
			`UPDATE groups SET name = $2, term_start = $3::date WHERE id = $1`, gid, in.Name, in.TermStart)
		return err
	})
	respondWrite(w, r, err, func() { w.WriteHeader(http.StatusNoContent) })
}

func (a *App) regenerateInvite(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	code := newInviteCode()
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, _ int64) error {
		_, err := tx.Exec(r.Context(), `UPDATE groups SET invite_code = $2 WHERE id = $1`, gid, code)
		return err
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusOK, map[string]string{"invite_code": code}) })
}

// GroupInfo — сведения о группе, которые получает каждый участник.
type GroupInfo struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	TermStart  string `json:"term_start"`
	InviteCode string `json:"invite_code,omitempty"`
	Role       string `json:"role"`
}

func loadGroup(ctx context.Context, q pgx.Tx, gid int64, role string) (GroupInfo, int64, error) {
	g := GroupInfo{ID: gid, Role: role}
	var version int64
	err := q.QueryRow(ctx, `
		SELECT name, to_char(term_start, 'YYYY-MM-DD'), invite_code, version FROM groups WHERE id = $1`,
		gid).Scan(&g.Name, &g.TermStart, &g.InviteCode, &version)
	if role != "starosta" {
		g.InviteCode = ""
	}
	return g, version, err
}
