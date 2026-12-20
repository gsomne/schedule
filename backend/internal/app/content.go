package app

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Lesson — пара в недельном расписании.
type Lesson struct {
	ID      int64  `json:"id"`
	Weekday int    `json:"weekday"`
	Pair    int    `json:"pair"`
	Parity  string `json:"parity"`
	Subject string `json:"subject"`
	Kind    string `json:"kind"`
	Room    string `json:"room"`
	Teacher string `json:"teacher"`
}

func tooLong(s string, n int) bool { return utf8.RuneCountInString(s) > n }

func (l *Lesson) validate() string {
	l.Subject, l.Room, l.Teacher = strings.TrimSpace(l.Subject), strings.TrimSpace(l.Room), strings.TrimSpace(l.Teacher)
	switch {
	case l.Weekday < 1 || l.Weekday > 6:
		return "день недели от 1 (пн) до 6 (сб)"
	case l.Pair < 1 || l.Pair > 7:
		return "номер пары от 1 до 7"
	case l.Parity != "all" && l.Parity != "odd" && l.Parity != "even":
		return "неделя: all, odd или even"
	case l.Kind != "lecture" && l.Kind != "practice" && l.Kind != "lab":
		return "вид занятия: lecture, practice или lab"
	case l.Subject == "" || tooLong(l.Subject, 120):
		return "укажите предмет (до 120 символов)"
	case tooLong(l.Room, 40) || tooLong(l.Teacher, 80):
		return "слишком длинная аудитория или фамилия преподавателя"
	}
	return ""
}

func (a *App) createLesson(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	var l Lesson
	if !readJSON(w, r, &l) {
		return
	}
	if msg := l.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO lessons (group_id, weekday, pair, parity, subject, kind, room, teacher, seq)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
			gid, l.Weekday, l.Pair, l.Parity, l.Subject, l.Kind, l.Room, l.Teacher, seq).Scan(&l.ID)
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusCreated, l) })
}

func (a *App) updateLesson(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	id, ok := pathID(r, "id")
	var l Lesson
	if !ok || !readJSON(w, r, &l) {
		if !ok {
			httpError(w, http.StatusNotFound, "запись не найдена")
		}
		return
	}
	if msg := l.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	l.ID = id
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		tag, err := tx.Exec(r.Context(), `
			UPDATE lessons SET weekday = $3, pair = $4, parity = $5, subject = $6, kind = $7,
			       room = $8, teacher = $9, seq = $10
			WHERE id = $1 AND group_id = $2 AND NOT deleted`,
			id, gid, l.Weekday, l.Pair, l.Parity, l.Subject, l.Kind, l.Room, l.Teacher, seq)
		return affected(tag.RowsAffected(), err)
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusOK, l) })
}

func affected(n int64, err error) error {
	if err != nil {
		return err
	}
	if n == 0 {
		return errNotFound
	}
	return nil
}

// softDelete помечает строку удалённой. Строка остаётся в таблице как
// «надгробие»: клиенты, синхронизирующиеся после удаления, получат её id
// в списке deleted и уберут у себя.
func (a *App) softDelete(table string) http.HandlerFunc {
	query := `UPDATE ` + table + ` SET deleted = true, seq = $3 WHERE id = $1 AND group_id = $2 AND NOT deleted`
	return func(w http.ResponseWriter, r *http.Request) {
		gid, _ := pathID(r, "gid")
		id, ok := pathID(r, "id")
		if !ok {
			httpError(w, http.StatusNotFound, "запись не найдена")
			return
		}
		err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
			tag, err := tx.Exec(r.Context(), query, id, gid, seq)
			return affected(tag.RowsAffected(), err)
		})
		respondWrite(w, r, err, func() { w.WriteHeader(http.StatusNoContent) })
	}
}

func (a *App) deleteLesson(w http.ResponseWriter, r *http.Request) {
	a.softDelete("lessons")(w, r)
}

// Change — разовое изменение пары на конкретную дату.
type Change struct {
	ID       int64   `json:"id"`
	LessonID int64   `json:"lesson_id"`
	Date     string  `json:"date"`
	Action   string  `json:"action"`
	NewRoom  string  `json:"new_room"`
	NewDate  *string `json:"new_date"`
	NewPair  *int    `json:"new_pair"`
	Note     string  `json:"note"`
}

func validDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

func (c *Change) validate() string {
	c.NewRoom, c.Note = strings.TrimSpace(c.NewRoom), strings.TrimSpace(c.Note)
	if !validDate(c.Date) {
		return "дата в формате ГГГГ-ММ-ДД"
	}
	if tooLong(c.Note, 200) || tooLong(c.NewRoom, 40) {
		return "слишком длинный комментарий или аудитория"
	}
	switch c.Action {
	case "cancel":
		c.NewRoom, c.NewDate, c.NewPair = "", nil, nil
	case "room":
		if c.NewRoom == "" {
			return "укажите новую аудиторию"
		}
		c.NewDate, c.NewPair = nil, nil
	case "move":
		if c.NewDate == nil || !validDate(*c.NewDate) || c.NewPair == nil || *c.NewPair < 1 || *c.NewPair > 7 {
			return "для переноса укажите новую дату и номер пары"
		}
	default:
		return "действие: cancel, room или move"
	}
	return ""
}

func (a *App) createChange(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	var c Change
	if !readJSON(w, r, &c) {
		return
	}
	if msg := c.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		// Пара должна принадлежать этой же группе.
		var exists bool
		if err := tx.QueryRow(r.Context(),
			`SELECT EXISTS (SELECT 1 FROM lessons WHERE id = $1 AND group_id = $2 AND NOT deleted)`,
			c.LessonID, gid).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return errNotFound
		}
		return tx.QueryRow(r.Context(), `
			INSERT INTO lesson_changes (group_id, lesson_id, on_date, action, new_room, new_date, new_pair, note, seq)
			VALUES ($1, $2, $3::date, $4, $5, $6::date, $7, $8, $9) RETURNING id`,
			gid, c.LessonID, c.Date, c.Action, c.NewRoom, c.NewDate, c.NewPair, c.Note, seq).Scan(&c.ID)
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusCreated, c) })
}

func (a *App) deleteChange(w http.ResponseWriter, r *http.Request) {
	a.softDelete("lesson_changes")(w, r)
}

// Announcement — объявление старосты.
type Announcement struct {
	ID         int64     `json:"id"`
	AuthorName string    `json:"author_name"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Pinned     bool      `json:"pinned"`
	Important  bool      `json:"important"`
	ReadCount  int       `json:"read_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type announcementInput struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Pinned    bool   `json:"pinned"`
	Important bool   `json:"important"`
}

func (in *announcementInput) validate() string {
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	if in.Title == "" || tooLong(in.Title, 140) {
		return "укажите заголовок (до 140 символов)"
	}
	if tooLong(in.Body, 4000) {
		return "текст объявления не длиннее 4000 символов"
	}
	return ""
}

const announcementCols = `a.id, u.name, a.title, a.body, a.pinned, a.important, a.read_count, a.created_at, a.updated_at`

func scanAnnouncement(row pgx.Row) (Announcement, error) {
	var x Announcement
	err := row.Scan(&x.ID, &x.AuthorName, &x.Title, &x.Body, &x.Pinned, &x.Important, &x.ReadCount, &x.CreatedAt, &x.UpdatedAt)
	return x, err
}

func (a *App) createAnnouncement(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	var in announcementInput
	if !readJSON(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	var out Announcement
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		var err error
		out, err = scanAnnouncement(tx.QueryRow(r.Context(), `
			WITH a AS (
				INSERT INTO announcements (group_id, author_id, title, body, pinned, important, seq)
				VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *
			)
			SELECT `+announcementCols+` FROM a JOIN users u ON u.id = a.author_id`,
			gid, userFrom(r.Context()).ID, in.Title, in.Body, in.Pinned, in.Important, seq))
		return err
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusCreated, out) })
}

func (a *App) updateAnnouncement(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	id, _ := pathID(r, "id")
	var in announcementInput
	if !readJSON(w, r, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	var out Announcement
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		var err error
		out, err = scanAnnouncement(tx.QueryRow(r.Context(), `
			WITH a AS (
				UPDATE announcements SET title = $3, body = $4, pinned = $5, important = $6,
				       updated_at = now(), seq = $7
				WHERE id = $1 AND group_id = $2 AND NOT deleted RETURNING *
			)
			SELECT `+announcementCols+` FROM a JOIN users u ON u.id = a.author_id`,
			id, gid, in.Title, in.Body, in.Pinned, in.Important, seq))
		return err
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusOK, out) })
}

func (a *App) deleteAnnouncement(w http.ResponseWriter, r *http.Request) {
	a.softDelete("announcements")(w, r)
}

// markRead отмечает объявление прочитанным. Повторный вызов ничего не меняет,
// поэтому клиент может спокойно повторять запрос из очереди после потери сети.
func (a *App) markRead(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	id, _ := pathID(r, "id")
	uid := userFrom(r.Context()).ID

	var already bool
	if err := a.db.QueryRow(r.Context(),
		`SELECT EXISTS (SELECT 1 FROM announcement_reads WHERE announcement_id = $1 AND user_id = $2)`,
		id, uid).Scan(&already); err != nil {
		serverError(w, r, err)
		return
	}
	if already {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		tag, err := tx.Exec(r.Context(), `
			INSERT INTO announcement_reads (announcement_id, user_id, group_id, seq)
			SELECT id, $3, group_id, $4 FROM announcements WHERE id = $1 AND group_id = $2 AND NOT deleted
			ON CONFLICT DO NOTHING`, id, gid, uid, seq)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// Либо объявления нет, либо параллельный запрос успел раньше.
			var ok bool
			if err := tx.QueryRow(r.Context(),
				`SELECT EXISTS (SELECT 1 FROM announcements WHERE id = $1 AND group_id = $2 AND NOT deleted)`,
				id, gid).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return errNotFound
			}
			return nil
		}
		_, err = tx.Exec(r.Context(),
			`UPDATE announcements SET read_count = read_count + 1, seq = $2 WHERE id = $1`, id, seq)
		return err
	})
	respondWrite(w, r, err, func() { w.WriteHeader(http.StatusNoContent) })
}

// listReads показывает старосте, кто прочитал объявление.
func (a *App) listReads(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	id, _ := pathID(r, "id")
	rows, err := a.db.Query(r.Context(), `
		SELECT u.id, u.name, rd.read_at IS NOT NULL, rd.read_at
		FROM members m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN announcement_reads rd ON rd.user_id = m.user_id AND rd.announcement_id = $2
		WHERE m.group_id = $1
		ORDER BY rd.read_at IS NULL, u.name`, gid, id)
	if err != nil {
		serverError(w, r, err)
		return
	}
	type reader struct {
		UserID int64      `json:"user_id"`
		Name   string     `json:"name"`
		Read   bool       `json:"read"`
		ReadAt *time.Time `json:"read_at"`
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (reader, error) {
		var x reader
		err := row.Scan(&x.UserID, &x.Name, &x.Read, &x.ReadAt)
		return x, err
	})
	if err != nil {
		serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// Deadline — срок сдачи работы.
type Deadline struct {
	ID      int64     `json:"id"`
	Subject string    `json:"subject"`
	Title   string    `json:"title"`
	Details string    `json:"details"`
	DueAt   time.Time `json:"due_at"`
}

func (d *Deadline) validate() string {
	d.Subject, d.Title, d.Details = strings.TrimSpace(d.Subject), strings.TrimSpace(d.Title), strings.TrimSpace(d.Details)
	switch {
	case d.Title == "" || tooLong(d.Title, 140):
		return "укажите, что нужно сдать (до 140 символов)"
	case tooLong(d.Subject, 120) || tooLong(d.Details, 2000):
		return "слишком длинный предмет или описание"
	case d.DueAt.IsZero():
		return "укажите срок"
	}
	return ""
}

func (a *App) createDeadline(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	var d Deadline
	if !readJSON(w, r, &d) {
		return
	}
	if msg := d.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		return tx.QueryRow(r.Context(), `
			INSERT INTO deadlines (group_id, subject, title, details, due_at, seq)
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			gid, d.Subject, d.Title, d.Details, d.DueAt, seq).Scan(&d.ID)
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusCreated, d) })
}

func (a *App) updateDeadline(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	id, _ := pathID(r, "id")
	var d Deadline
	if !readJSON(w, r, &d) {
		return
	}
	if msg := d.validate(); msg != "" {
		httpError(w, http.StatusBadRequest, msg)
		return
	}
	d.ID = id
	err := a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		tag, err := tx.Exec(r.Context(), `
			UPDATE deadlines SET subject = $3, title = $4, details = $5, due_at = $6, seq = $7
			WHERE id = $1 AND group_id = $2 AND NOT deleted`,
			id, gid, d.Subject, d.Title, d.Details, d.DueAt, seq)
		return affected(tag.RowsAffected(), err)
	})
	respondWrite(w, r, err, func() { writeJSON(w, http.StatusOK, d) })
}

func (a *App) deleteDeadline(w http.ResponseWriter, r *http.Request) {
	a.softDelete("deadlines")(w, r)
}

// markDone ставит или снимает личную отметку «сдано». Запрос идемпотентен.
func (a *App) markDone(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	id, _ := pathID(r, "id")
	var in struct {
		Done bool `json:"done"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	uid := userFrom(r.Context()).ID
	var current *bool
	err := a.db.QueryRow(r.Context(),
		`SELECT done FROM deadline_marks WHERE deadline_id = $1 AND user_id = $2`, id, uid).Scan(&current)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		serverError(w, r, err)
		return
	}
	if current != nil && *current == in.Done {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	err = a.writeTx(r.Context(), gid, func(tx pgx.Tx, seq int64) error {
		tag, err := tx.Exec(r.Context(), `
			INSERT INTO deadline_marks (deadline_id, user_id, group_id, done, seq)
			SELECT id, $3, group_id, $4, $5 FROM deadlines WHERE id = $1 AND group_id = $2 AND NOT deleted
			ON CONFLICT (deadline_id, user_id) DO UPDATE SET done = EXCLUDED.done, seq = EXCLUDED.seq`,
			id, gid, uid, in.Done, seq)
		return affected(tag.RowsAffected(), err)
	})
	respondWrite(w, r, err, func() { w.WriteHeader(http.StatusNoContent) })
}
