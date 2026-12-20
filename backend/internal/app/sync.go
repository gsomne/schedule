package app

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// Member — участник группы.
type Member struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Role   string `json:"role"`
}

// Mark — личная отметка о сдаче работы.
type Mark struct {
	DeadlineID int64 `json:"deadline_id"`
	Done       bool  `json:"done"`
}

// Deleted перечисляет id строк, удалённых после курсора клиента.
type Deleted struct {
	Lessons       []int64 `json:"lessons"`
	Changes       []int64 `json:"changes"`
	Announcements []int64 `json:"announcements"`
	Deadlines     []int64 `json:"deadlines"`
}

// SyncResponse — ответ на запрос синхронизации. При full=true клиент
// заменяет свои данные целиком, иначе применяет изменения поверх них.
type SyncResponse struct {
	Cursor        int64          `json:"cursor"`
	Full          bool           `json:"full"`
	Group         GroupInfo      `json:"group"`
	Members       []Member       `json:"members"`
	Lessons       []Lesson       `json:"lessons"`
	Changes       []Change       `json:"changes"`
	Announcements []Announcement `json:"announcements"`
	Deadlines     []Deadline     `json:"deadlines"`
	Reads         []int64        `json:"reads"`
	Marks         []Mark         `json:"marks"`
	Deleted       Deleted        `json:"deleted"`
}

// sync отдаёт всё, что изменилось в группе после версии since.
//
// Чтение идёт в одной транзакции REPEATABLE READ, поэтому версия группы и
// строки берутся из одного снимка: в ответ попадают ровно строки с
// since < seq <= cursor. Если с прошлого раза ничего не изменилось и клиент
// прислал If-None-Match с прежним ETag, сервер отвечает 304 без тела.
func (a *App) sync(w http.ResponseWriter, r *http.Request) {
	gid, _ := pathID(r, "gid")
	since := int64(0)
	if s := r.URL.Query().Get("since"); s != "" {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil || v < 0 {
			httpError(w, http.StatusBadRequest, "since должен быть неотрицательным числом")
			return
		}
		since = v
	}
	ctx := r.Context()
	uid := userFrom(ctx).ID

	tx, err := a.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		serverError(w, r, err)
		return
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	group, version, err := loadGroup(ctx, tx, gid, roleFrom(ctx))
	if err != nil {
		serverError(w, r, err)
		return
	}
	// Курсор из будущего бывает, если база была пересоздана: отдаём всё заново.
	if since > version {
		since = 0
	}
	etag := fmt.Sprintf(`"g%d-v%d"`, gid, version)
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", etag)
	if since == version && r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	resp, err := collect(ctx, tx, gid, uid, since)
	if err != nil {
		serverError(w, r, err)
		return
	}
	resp.Cursor = version
	resp.Group = group
	writeJSON(w, http.StatusOK, resp)
}

func collect(ctx context.Context, tx pgx.Tx, gid, uid, since int64) (*SyncResponse, error) {
	full := since == 0
	resp := &SyncResponse{
		Full: full, Members: []Member{}, Lessons: []Lesson{}, Changes: []Change{},
		Announcements: []Announcement{}, Deadlines: []Deadline{}, Reads: []int64{}, Marks: []Mark{},
		Deleted: Deleted{Lessons: []int64{}, Changes: []int64{}, Announcements: []int64{}, Deadlines: []int64{}},
	}
	// При полной выгрузке надгробия не нужны: у клиента ещё ничего нет.
	alive := ""
	if full {
		alive = " AND NOT x.deleted"
	}

	type step struct {
		sql  string
		scan func(pgx.Rows) error
	}
	steps := []step{
		{`SELECT m.user_id, u.name, m.role FROM members m JOIN users u ON u.id = m.user_id
		  WHERE m.group_id = $1 AND m.seq > $2 ORDER BY u.name`,
			func(rows pgx.Rows) error {
				var m Member
				if err := rows.Scan(&m.UserID, &m.Name, &m.Role); err != nil {
					return err
				}
				resp.Members = append(resp.Members, m)
				return nil
			}},
		{`SELECT x.id, x.deleted, x.weekday, x.pair, x.parity, x.subject, x.kind, x.room, x.teacher
		  FROM lessons x WHERE x.group_id = $1 AND x.seq > $2` + alive + ` ORDER BY x.seq`,
			func(rows pgx.Rows) error {
				var l Lesson
				var del bool
				if err := rows.Scan(&l.ID, &del, &l.Weekday, &l.Pair, &l.Parity, &l.Subject, &l.Kind, &l.Room, &l.Teacher); err != nil {
					return err
				}
				if del {
					resp.Deleted.Lessons = append(resp.Deleted.Lessons, l.ID)
				} else {
					resp.Lessons = append(resp.Lessons, l)
				}
				return nil
			}},
		{`SELECT x.id, x.deleted, x.lesson_id, to_char(x.on_date, 'YYYY-MM-DD'), x.action, x.new_room,
		         to_char(x.new_date, 'YYYY-MM-DD'), x.new_pair, x.note
		  FROM lesson_changes x WHERE x.group_id = $1 AND x.seq > $2` + alive + ` ORDER BY x.seq`,
			func(rows pgx.Rows) error {
				var c Change
				var del bool
				var pair *int16
				if err := rows.Scan(&c.ID, &del, &c.LessonID, &c.Date, &c.Action, &c.NewRoom, &c.NewDate, &pair, &c.Note); err != nil {
					return err
				}
				if pair != nil {
					p := int(*pair)
					c.NewPair = &p
				}
				if del {
					resp.Deleted.Changes = append(resp.Deleted.Changes, c.ID)
				} else {
					resp.Changes = append(resp.Changes, c)
				}
				return nil
			}},
		{`SELECT x.deleted, ` + "x.id, u.name, x.title, x.body, x.pinned, x.important, x.read_count, x.created_at, x.updated_at" + `
		  FROM announcements x JOIN users u ON u.id = x.author_id
		  WHERE x.group_id = $1 AND x.seq > $2` + alive + ` ORDER BY x.seq`,
			func(rows pgx.Rows) error {
				var a Announcement
				var del bool
				if err := rows.Scan(&del, &a.ID, &a.AuthorName, &a.Title, &a.Body, &a.Pinned, &a.Important, &a.ReadCount, &a.CreatedAt, &a.UpdatedAt); err != nil {
					return err
				}
				if del {
					resp.Deleted.Announcements = append(resp.Deleted.Announcements, a.ID)
				} else {
					resp.Announcements = append(resp.Announcements, a)
				}
				return nil
			}},
		{`SELECT x.id, x.deleted, x.subject, x.title, x.details, x.due_at
		  FROM deadlines x WHERE x.group_id = $1 AND x.seq > $2` + alive + ` ORDER BY x.seq`,
			func(rows pgx.Rows) error {
				var d Deadline
				var del bool
				if err := rows.Scan(&d.ID, &del, &d.Subject, &d.Title, &d.Details, &d.DueAt); err != nil {
					return err
				}
				if del {
					resp.Deleted.Deadlines = append(resp.Deleted.Deadlines, d.ID)
				} else {
					resp.Deadlines = append(resp.Deadlines, d)
				}
				return nil
			}},
	}
	for _, s := range steps {
		if err := scanAll(ctx, tx, s.sql, s.scan, gid, since); err != nil {
			return nil, err
		}
	}

	// Личные отметки текущего пользователя.
	if err := scanAll(ctx, tx,
		`SELECT announcement_id FROM announcement_reads WHERE group_id = $1 AND user_id = $3 AND seq > $2`,
		func(rows pgx.Rows) error {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return err
			}
			resp.Reads = append(resp.Reads, id)
			return nil
		}, gid, since, uid); err != nil {
		return nil, err
	}
	if err := scanAll(ctx, tx,
		`SELECT deadline_id, done FROM deadline_marks WHERE group_id = $1 AND user_id = $3 AND seq > $2`,
		func(rows pgx.Rows) error {
			var m Mark
			if err := rows.Scan(&m.DeadlineID, &m.Done); err != nil {
				return err
			}
			resp.Marks = append(resp.Marks, m)
			return nil
		}, gid, since, uid); err != nil {
		return nil, err
	}
	return resp, nil
}

func scanAll(ctx context.Context, tx pgx.Tx, sql string, scan func(pgx.Rows) error, args ...any) error {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}
