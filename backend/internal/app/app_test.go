package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"para/migrations"
)

// Тесты работают с настоящим PostgreSQL. Адрес базы берётся из
// TEST_DATABASE_URL; схема public в ней пересоздаётся перед запуском.
var testDB *pgxpool.Pool

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		fmt.Println("TEST_DATABASE_URL не задан, тесты пропущены")
		os.Exit(0)
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	if _, err := db.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		panic(err)
	}
	if err := Migrate(ctx, db, migrations.FS); err != nil {
		panic(err)
	}
	testDB = db
	code := m.Run()
	db.Close()
	os.Exit(code)
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

var userCounter int
var counterMu sync.Mutex

func newServer(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(New(testDB, Config{}).Handler())
	t.Cleanup(srv.Close)
	return srv
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: srv.URL, http: &http.Client{Jar: jar}}
}

// do выполняет запрос и раскладывает JSON-ответ в out (если out не nil).
func (c *client) do(method, path string, body any, out any, hdr ...string) *http.Response {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if out != nil && len(data) > 0 && resp.StatusCode < 300 {
		if err := json.Unmarshal(data, out); err != nil {
			c.t.Fatalf("%s %s: %v: %s", method, path, err, data)
		}
	}
	return resp
}

func (c *client) expect(status int, method, path string, body any, out any) {
	c.t.Helper()
	if resp := c.do(method, path, body, out); resp.StatusCode != status {
		c.t.Fatalf("%s %s: ожидали %d, получили %d", method, path, status, resp.StatusCode)
	}
}

func (c *client) register(name string) {
	c.t.Helper()
	counterMu.Lock()
	userCounter++
	login := fmt.Sprintf("u%d_%d", userCounter, time.Now().UnixNano()%100000)
	counterMu.Unlock()
	c.expect(http.StatusCreated, "POST", "/api/auth/register",
		credentials{Login: login, Name: name, Password: "secret-pass"}, nil)
}

// setupGroup создаёт группу со старостой и одним студентом.
func setupGroup(t *testing.T, srv *httptest.Server) (starosta, student *client, gid int64) {
	starosta, student = newClient(t, srv), newClient(t, srv)
	starosta.register("Староста")
	student.register("Студент")
	var m Membership
	starosta.expect(http.StatusCreated, "POST", "/api/groups", groupInput{Name: "ИКБО-00-00", TermStart: "2026-09-01"}, &m)
	var sr SyncResponse
	starosta.expect(http.StatusOK, "GET", fmt.Sprintf("/api/groups/%d/sync", m.GroupID), nil, &sr)
	// Код вводим в нижнем регистре и без дефиса: сервер должен его понять.
	code := strings.ToLower(strings.ReplaceAll(sr.Group.InviteCode, "-", ""))
	student.expect(http.StatusOK, "POST", "/api/groups/join", map[string]string{"code": code}, nil)
	return starosta, student, m.GroupID
}

func TestAuth(t *testing.T) {
	srv := newServer(t)
	c := newClient(t, srv)
	c.expect(http.StatusUnauthorized, "GET", "/api/me", nil, nil)

	c.expect(http.StatusCreated, "POST", "/api/auth/register", credentials{Login: "Ivan.Petrov", Name: "Иван", Password: "12345678"}, nil)
	var me struct{ User User }
	c.expect(http.StatusOK, "GET", "/api/me", nil, &me)
	if me.User.Login != "ivan.petrov" {
		t.Fatalf("логин должен храниться в нижнем регистре, получили %q", me.User.Login)
	}

	other := newClient(t, srv)
	other.expect(http.StatusConflict, "POST", "/api/auth/register", credentials{Login: "ivan.petrov", Name: "Другой", Password: "12345678"}, nil)
	other.expect(http.StatusBadRequest, "POST", "/api/auth/register", credentials{Login: "x", Name: "Коротко", Password: "12345678"}, nil)
	other.expect(http.StatusBadRequest, "POST", "/api/auth/register", credentials{Login: "short.pass", Name: "Коротко", Password: "123"}, nil)
	other.expect(http.StatusUnauthorized, "POST", "/api/auth/login", credentials{Login: "ivan.petrov", Password: "wrong-pass"}, nil)
	other.expect(http.StatusUnauthorized, "POST", "/api/auth/login", credentials{Login: "nobody", Password: "wrong-pass"}, nil)
	other.expect(http.StatusOK, "POST", "/api/auth/login", credentials{Login: "IVAN.PETROV", Password: "12345678"}, nil)
	other.expect(http.StatusOK, "GET", "/api/me", nil, nil)

	c.expect(http.StatusNoContent, "POST", "/api/auth/logout", map[string]any{}, nil)
	c.expect(http.StatusUnauthorized, "GET", "/api/me", nil, nil)
	// Выход в одном браузере не выкидывает из другого.
	other.expect(http.StatusOK, "GET", "/api/me", nil, nil)
}

func TestRoles(t *testing.T) {
	srv := newServer(t)
	starosta, student, gid := setupGroup(t, srv)
	lesson := Lesson{Weekday: 1, Pair: 1, Parity: "all", Subject: "Физика", Kind: "lecture"}

	student.expect(http.StatusForbidden, "POST", fmt.Sprintf("/api/groups/%d/lessons", gid), lesson, nil)
	starosta.expect(http.StatusCreated, "POST", fmt.Sprintf("/api/groups/%d/lessons", gid), lesson, nil)

	var sr SyncResponse
	student.expect(http.StatusOK, "GET", fmt.Sprintf("/api/groups/%d/sync", gid), nil, &sr)
	if sr.Group.InviteCode != "" {
		t.Fatal("студент не должен видеть код приглашения")
	}
	if len(sr.Members) != 2 || sr.Group.Role != "student" {
		t.Fatalf("ожидали двух участников и роль student: %+v", sr)
	}

	outsider := newClient(t, srv)
	outsider.register("Чужой")
	outsider.expect(http.StatusForbidden, "GET", fmt.Sprintf("/api/groups/%d/sync", gid), nil, nil)
	outsider.expect(http.StatusNotFound, "POST", "/api/groups/join", map[string]string{"code": "NONE-NONE"}, nil)

	// Староста другой группы не может трогать чужие записи.
	otherStarosta, _, otherGid := setupGroup(t, srv)
	otherStarosta.expect(http.StatusForbidden, "DELETE", fmt.Sprintf("/api/groups/%d/lessons/%d", gid, sr.Lessons[0].ID), nil, nil)
	otherStarosta.expect(http.StatusNotFound, "DELETE", fmt.Sprintf("/api/groups/%d/lessons/%d", otherGid, sr.Lessons[0].ID), nil, nil)
}

func TestValidation(t *testing.T) {
	srv := newServer(t)
	starosta, _, gid := setupGroup(t, srv)
	path := fmt.Sprintf("/api/groups/%d/lessons", gid)
	for _, l := range []Lesson{
		{Weekday: 7, Pair: 1, Parity: "all", Subject: "Физика", Kind: "lecture"},
		{Weekday: 1, Pair: 8, Parity: "all", Subject: "Физика", Kind: "lecture"},
		{Weekday: 1, Pair: 1, Parity: "both", Subject: "Физика", Kind: "lecture"},
		{Weekday: 1, Pair: 1, Parity: "all", Subject: "  ", Kind: "lecture"},
	} {
		starosta.expect(http.StatusBadRequest, "POST", path, l, nil)
	}
	// Изменяющий запрос без JSON отклоняется (защита от подделки форм).
	req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader("weekday=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := starosta.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("ожидали 415, получили %d", resp.StatusCode)
	}
	starosta.expect(http.StatusBadRequest, "POST", fmt.Sprintf("/api/groups/%d/changes", gid),
		Change{LessonID: 1, Date: "2026-12-01", Action: "move"}, nil)
}

func TestDeltaSync(t *testing.T) {
	srv := newServer(t)
	starosta, student, gid := setupGroup(t, srv)
	base := fmt.Sprintf("/api/groups/%d", gid)

	var full SyncResponse
	student.expect(http.StatusOK, "GET", base+"/sync", nil, &full)
	if !full.Full {
		t.Fatal("запрос без since должен вернуть полную выгрузку")
	}
	c0 := full.Cursor

	var l Lesson
	starosta.expect(http.StatusCreated, "POST", base+"/lessons", Lesson{Weekday: 2, Pair: 3, Parity: "odd", Subject: "Базы данных", Kind: "lab", Room: "И-207"}, &l)
	var an Announcement
	starosta.expect(http.StatusCreated, "POST", base+"/announcements", announcementInput{Title: "Собрание", Body: "В 13:00"}, &an)
	if an.AuthorName != "Староста" {
		t.Fatalf("в объявлении должно быть имя автора, получили %q", an.AuthorName)
	}
	var ch Change
	starosta.expect(http.StatusCreated, "POST", base+"/changes", Change{LessonID: l.ID, Date: "2026-12-15", Action: "room", NewRoom: "А-1"}, &ch)

	var d1 SyncResponse
	student.expect(http.StatusOK, "GET", fmt.Sprintf("%s/sync?since=%d", base, c0), nil, &d1)
	if d1.Full || len(d1.Lessons) != 1 || len(d1.Announcements) != 1 || len(d1.Changes) != 1 || len(d1.Members) != 0 {
		t.Fatalf("дельта должна содержать только новые строки: %+v", d1)
	}
	if d1.Cursor != c0+3 {
		t.Fatalf("курсор должен вырасти на 3: было %d, стало %d", c0, d1.Cursor)
	}

	// Изменение и удаление.
	l.Room = "И-102"
	starosta.expect(http.StatusOK, "PUT", fmt.Sprintf("%s/lessons/%d", base, l.ID), l, nil)
	starosta.expect(http.StatusNoContent, "DELETE", fmt.Sprintf("%s/announcements/%d", base, an.ID), nil, nil)
	starosta.expect(http.StatusNotFound, "DELETE", fmt.Sprintf("%s/announcements/%d", base, an.ID), nil, nil)

	var d2 SyncResponse
	resp := student.do("GET", fmt.Sprintf("%s/sync?since=%d", base, d1.Cursor), nil, &d2)
	if len(d2.Lessons) != 1 || d2.Lessons[0].Room != "И-102" || len(d2.Announcements) != 0 {
		t.Fatalf("ожидали изменённую пару без объявлений: %+v", d2)
	}
	if len(d2.Deleted.Announcements) != 1 || d2.Deleted.Announcements[0] != an.ID {
		t.Fatalf("удалённое объявление должно прийти как надгробие: %+v", d2.Deleted)
	}
	etag := resp.Header.Get("ETag")

	// Ничего не изменилось: 304 без тела.
	resp = student.do("GET", fmt.Sprintf("%s/sync?since=%d", base, d2.Cursor), nil, nil, "If-None-Match", etag)
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("ожидали 304, получили %d", resp.StatusCode)
	}

	// Полная выгрузка не содержит надгробий.
	var f2 SyncResponse
	student.expect(http.StatusOK, "GET", base+"/sync", nil, &f2)
	if len(f2.Announcements) != 0 || len(f2.Deleted.Announcements) != 0 || len(f2.Lessons) != 1 {
		t.Fatalf("полная выгрузка: %+v", f2)
	}

	// Курсор из будущего (база пересоздана) приводит к полной выгрузке.
	var f3 SyncResponse
	student.expect(http.StatusOK, "GET", base+"/sync?since=999999", nil, &f3)
	if !f3.Full {
		t.Fatal("курсор больше версии группы должен давать полную выгрузку")
	}
}

func TestPersonalMarks(t *testing.T) {
	srv := newServer(t)
	starosta, student, gid := setupGroup(t, srv)
	base := fmt.Sprintf("/api/groups/%d", gid)

	var an Announcement
	starosta.expect(http.StatusCreated, "POST", base+"/announcements", announcementInput{Title: "Важно", Important: true}, &an)
	var d Deadline
	starosta.expect(http.StatusCreated, "POST", base+"/deadlines", Deadline{Title: "Лаба 1", DueAt: time.Now().Add(48 * time.Hour)}, &d)

	// Повтор отметки (как при повторной отправке из очереди) не удваивает счётчик.
	for i := 0; i < 3; i++ {
		student.expect(http.StatusNoContent, "PUT", fmt.Sprintf("%s/announcements/%d/read", base, an.ID), map[string]any{}, nil)
		student.expect(http.StatusNoContent, "PUT", fmt.Sprintf("%s/deadlines/%d/done", base, d.ID), map[string]bool{"done": true}, nil)
	}
	student.expect(http.StatusNotFound, "PUT", fmt.Sprintf("%s/announcements/%d/read", base, 999999), map[string]any{}, nil)

	var s SyncResponse
	student.expect(http.StatusOK, "GET", base+"/sync", nil, &s)
	if len(s.Reads) != 1 || len(s.Marks) != 1 || !s.Marks[0].Done || s.Announcements[0].ReadCount != 1 {
		t.Fatalf("личные отметки студента: %+v", s)
	}
	var st SyncResponse
	starosta.expect(http.StatusOK, "GET", base+"/sync", nil, &st)
	if len(st.Reads) != 0 || len(st.Marks) != 0 {
		t.Fatalf("староста не должен получать чужие отметки: %+v", st)
	}
	var readers []struct {
		Name string
		Read bool
	}
	starosta.expect(http.StatusOK, "GET", fmt.Sprintf("%s/announcements/%d/reads", base, an.ID), nil, &readers)
	if len(readers) != 2 || !readers[0].Read || readers[1].Read {
		t.Fatalf("список прочитавших: %+v", readers)
	}

	student.expect(http.StatusNoContent, "PUT", fmt.Sprintf("%s/deadlines/%d/done", base, d.ID), map[string]bool{"done": false}, nil)
	var s2 SyncResponse
	student.expect(http.StatusOK, "GET", fmt.Sprintf("%s/sync?since=%d", base, s.Cursor), nil, &s2)
	if len(s2.Marks) != 1 || s2.Marks[0].Done {
		t.Fatalf("снятая отметка должна прийти в дельте: %+v", s2.Marks)
	}
}

// TestConcurrentWritesNoGaps проверяет главное свойство курсора: клиент,
// который синхронизируется во время параллельных записей, в итоге получает
// каждую строку, и ни одна не теряется между двумя запросами.
func TestConcurrentWritesNoGaps(t *testing.T) {
	srv := newServer(t)
	starosta, student, gid := setupGroup(t, srv)
	base := fmt.Sprintf("/api/groups/%d", gid)

	const writers, perWriter = 8, 25
	created := make(chan int64, writers*perWriter)
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				var an Announcement
				resp := starosta.do("POST", base+"/announcements", announcementInput{Title: fmt.Sprintf("%d-%d", w, i)}, &an)
				if resp.StatusCode != http.StatusCreated {
					t.Errorf("запись %d-%d: %d", w, i, resp.StatusCode)
					return
				}
				created <- an.ID
			}
		}(w)
	}

	seen := map[int64]bool{}
	var cursor int64
	poll := func() {
		var s SyncResponse
		student.expect(http.StatusOK, "GET", fmt.Sprintf("%s/sync?since=%d", base, cursor), nil, &s)
		if s.Cursor < cursor {
			t.Fatalf("курсор уменьшился: %d -> %d", cursor, s.Cursor)
		}
		for _, a := range s.Announcements {
			seen[a.ID] = true
		}
		cursor = s.Cursor
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	polls := 0
loop:
	for {
		select {
		case <-done:
			break loop
		default:
			poll()
			polls++
		}
	}
	poll()
	close(created)
	n := 0
	for id := range created {
		n++
		if !seen[id] {
			t.Errorf("объявление %d не дошло до клиента", id)
		}
	}
	if n != writers*perWriter {
		t.Fatalf("создано %d из %d", n, writers*perWriter)
	}
	t.Logf("записей: %d, опросов во время записи: %d", n, polls)
}

func TestGzip(t *testing.T) {
	srv := newServer(t)
	starosta, student, gid := setupGroup(t, srv)
	base := fmt.Sprintf("/api/groups/%d", gid)
	for i := 0; i < 20; i++ {
		starosta.expect(http.StatusCreated, "POST", base+"/announcements",
			announcementInput{Title: fmt.Sprintf("Объявление %d", i), Body: strings.Repeat("Текст объявления. ", 10)}, nil)
	}
	// Явный Accept-Encoding отключает прозрачную распаковку в клиенте Go.
	resp := student.do("GET", base+"/sync", nil, nil, "Accept-Encoding", "gzip")
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatal("большой JSON должен сжиматься")
	}
	resp = student.do("GET", "/api/health", nil, nil, "Accept-Encoding", "gzip")
	if resp.Header.Get("Content-Encoding") != "" {
		t.Fatal("короткий ответ сжимать незачем")
	}
}

func TestSeed(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	if err := Seed(ctx, testDB, now); err != nil {
		t.Fatal(err)
	}
	// Повторный запуск ничего не дублирует.
	if err := Seed(ctx, testDB, now); err != nil {
		t.Fatal(err)
	}
	srv := newServer(t)
	c := newClient(t, srv)
	var me struct{ Groups []Membership }
	c.expect(http.StatusOK, "POST", "/api/auth/login", credentials{Login: "student", Password: DemoPassword}, &me)
	if len(me.Groups) != 1 {
		t.Fatalf("демо-студент должен состоять в одной группе: %+v", me.Groups)
	}
	var s SyncResponse
	c.expect(http.StatusOK, "GET", fmt.Sprintf("/api/groups/%d/sync", me.Groups[0].GroupID), nil, &s)
	if len(s.Lessons) != len(demoLessons) || len(s.Members) != len(demoStudents)+1 || len(s.Changes) != 3 {
		t.Fatalf("демо-данные: пар %d, участников %d, изменений %d", len(s.Lessons), len(s.Members), len(s.Changes))
	}
}
