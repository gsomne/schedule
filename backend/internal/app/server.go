// Package app содержит HTTP-сервер приложения «Пара».
package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config задаёт параметры сервера.
type Config struct {
	StaticDir    string // каталог со сборкой клиента; пусто — статику не раздаём
	SecureCookie bool   // ставить флаг Secure на cookie сессии (за HTTPS)
}

// App хранит зависимости обработчиков.
type App struct {
	db  *pgxpool.Pool
	cfg Config
}

// New создаёт приложение поверх пула соединений.
func New(db *pgxpool.Pool, cfg Config) *App {
	return &App{db: db, cfg: cfg}
}

// Handler собирает маршруты и промежуточные обработчики.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /api/auth/register", a.register)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.HandleFunc("POST /api/auth/logout", a.logout)
	mux.HandleFunc("GET /api/me", a.auth(a.me))

	mux.HandleFunc("POST /api/groups", a.auth(a.createGroup))
	mux.HandleFunc("POST /api/groups/join", a.auth(a.joinGroup))
	mux.HandleFunc("PUT /api/groups/{gid}", a.starosta(a.updateGroup))
	mux.HandleFunc("POST /api/groups/{gid}/invite", a.starosta(a.regenerateInvite))
	mux.HandleFunc("GET /api/groups/{gid}/sync", a.member(a.sync))

	mux.HandleFunc("POST /api/groups/{gid}/lessons", a.starosta(a.createLesson))
	mux.HandleFunc("PUT /api/groups/{gid}/lessons/{id}", a.starosta(a.updateLesson))
	mux.HandleFunc("DELETE /api/groups/{gid}/lessons/{id}", a.starosta(a.deleteLesson))

	mux.HandleFunc("POST /api/groups/{gid}/changes", a.starosta(a.createChange))
	mux.HandleFunc("DELETE /api/groups/{gid}/changes/{id}", a.starosta(a.deleteChange))

	mux.HandleFunc("POST /api/groups/{gid}/announcements", a.starosta(a.createAnnouncement))
	mux.HandleFunc("PUT /api/groups/{gid}/announcements/{id}", a.starosta(a.updateAnnouncement))
	mux.HandleFunc("DELETE /api/groups/{gid}/announcements/{id}", a.starosta(a.deleteAnnouncement))
	mux.HandleFunc("PUT /api/groups/{gid}/announcements/{id}/read", a.member(a.markRead))
	mux.HandleFunc("GET /api/groups/{gid}/announcements/{id}/reads", a.starosta(a.listReads))

	mux.HandleFunc("POST /api/groups/{gid}/deadlines", a.starosta(a.createDeadline))
	mux.HandleFunc("PUT /api/groups/{gid}/deadlines/{id}", a.starosta(a.updateDeadline))
	mux.HandleFunc("DELETE /api/groups/{gid}/deadlines/{id}", a.starosta(a.deleteDeadline))
	mux.HandleFunc("PUT /api/groups/{gid}/deadlines/{id}/done", a.member(a.markDone))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		httpError(w, http.StatusNotFound, "нет такого метода API")
	})

	if a.cfg.StaticDir != "" {
		mux.Handle("/", staticHandler(a.cfg.StaticDir))
	}

	return logRequests(gzipMiddleware(requireJSON(mux)))
}

// requireJSON отклоняет POST и PUT без Content-Type: application/json.
// Браузер не отправит такой запрос с чужого сайта без предварительной проверки
// CORS (для DELETE она обязательна и так), поэтому вместе с SameSite=Lax это
// закрывает подделку запросов.
func requireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method == http.MethodPost || r.Method == http.MethodPut) && strings.HasPrefix(r.URL.Path, "/api/") {
			ct := r.Header.Get("Content-Type")
			if !strings.HasPrefix(ct, "application/json") {
				httpError(w, http.StatusUnsupportedMediaType, "ожидается JSON")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if rec.status >= 500 {
			log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Microsecond))
		}
	})
}

// --- ответы ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func httpError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		httpError(w, http.StatusBadRequest, "не удалось разобрать JSON")
		return false
	}
	return true
}

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return id, err == nil && id > 0
}

// serverError пишет ошибку в журнал и отвечает клиенту без подробностей.
func serverError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	httpError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}

// errNotFound возвращают функции записи, когда строки нет в группе.
var errNotFound = errors.New("not found")

// writeTx выполняет fn в транзакции, предварительно получив новую версию группы.
// UPDATE блокирует строку группы до конца транзакции, поэтому записи в одну
// группу идут строго по очереди и версии фиксируются в порядке возрастания.
// Благодаря этому клиент, получивший курсор N, не пропустит строку с seq <= N.
func (a *App) writeTx(ctx context.Context, gid int64, fn func(tx pgx.Tx, seq int64) error) error {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var seq int64
	if err := tx.QueryRow(ctx,
		`UPDATE groups SET version = version + 1 WHERE id = $1 RETURNING version`, gid,
	).Scan(&seq); err != nil {
		return err
	}
	if err := fn(tx, seq); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// respondWrite переводит ошибку функции записи в HTTP-ответ.
func respondWrite(w http.ResponseWriter, r *http.Request, err error, ok func()) {
	switch {
	case err == nil:
		ok()
	case errors.Is(err, errNotFound), errors.Is(err, pgx.ErrNoRows):
		httpError(w, http.StatusNotFound, "запись не найдена")
	default:
		serverError(w, r, err)
	}
}
