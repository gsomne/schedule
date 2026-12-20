package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// DemoPassword — пароль всех демонстрационных пользователей.
const DemoPassword = "para2026"

// DemoInvite — код приглашения демонстрационной группы.
const DemoInvite = "PARA-2026"

var demoStudents = []string{
	"Илья Воронцов", "Алина Гусева", "Богдан Ершов", "Варвара Лосева", "Глеб Мартынов",
	"Дарья Носкова", "Егор Панфилов", "Злата Рябова", "Кирилл Семёнов", "Лидия Туманова",
	"Матвей Уваров", "Ника Фомина", "Олег Харитонов", "Полина Цветкова", "Роман Чернов",
	"Софья Шилова", "Тимур Щукин", "Ульяна Юдина", "Фёдор Яковлев", "Мирон Абрамов",
	"Ева Белякова", "Артём Валиев", "Ксения Горбунова",
}

type demoLesson struct {
	weekday, pair    int
	parity, kind     string
	subject, teacher string
	room             string
}

var demoLessons = []demoLesson{
	{1, 1, "all", "lecture", "Математический анализ", "Белова И. С.", "А-124"},
	{1, 2, "all", "practice", "Математический анализ", "Белова И. С.", "А-318"},
	{1, 3, "odd", "lab", "Технологии разработки ПО", "Гришин П. А.", "И-205"},
	{1, 3, "even", "practice", "Иностранный язык", "Ковалёва Н. Д.", "Г-412"},
	{2, 2, "all", "lecture", "Объектно-ориентированное программирование", "Орлов В. М.", "А-9"},
	{2, 3, "all", "lab", "Объектно-ориентированное программирование", "Орлов В. М.", "И-311"},
	{2, 4, "even", "lecture", "Физика", "Тихонова Е. А.", "А-15"},
	{3, 1, "all", "lecture", "Технологии разработки ПО", "Гришин П. А.", "А-101"},
	{3, 2, "all", "practice", "Дискретная математика", "Зуев Д. К.", "В-210"},
	{3, 3, "odd", "lab", "Физика", "Тихонова Е. А.", "Б-104"},
	{4, 3, "all", "lecture", "Базы данных", "Морозова Л. Р.", "А-124"},
	{4, 4, "all", "lab", "Базы данных", "Морозова Л. Р.", "И-207"},
	{4, 5, "odd", "practice", "Физическая культура", "", "Спорткомплекс"},
	{5, 1, "even", "lecture", "Дискретная математика", "Зуев Д. К.", "А-9"},
	{5, 2, "all", "practice", "Технологии разработки ПО", "Гришин П. А.", "И-205"},
	{5, 3, "all", "practice", "Физическая культура", "", "Спорткомплекс"},
	{6, 2, "odd", "lecture", "История России", "Савельев А. Н.", "А-15"},
}

// Seed создаёт демонстрационную группу, если её ещё нет. Даты изменений,
// объявлений и дедлайнов отсчитываются от now, чтобы демо всегда выглядело живым.
func Seed(ctx context.Context, db *pgxpool.Pool, now time.Time) error {
	var exists bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM groups WHERE invite_code = $1)`, DemoInvite).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(DemoPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	msk, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		return err
	}
	now = now.In(msk)
	day := func(offset int, hour, minute int) time.Time {
		d := now.AddDate(0, 0, offset)
		return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, msk)
	}
	// Понедельник текущей недели.
	wd := int(now.Weekday())
	if wd == 0 {
		wd = 7
	}
	monday := day(1-wd, 0, 0)
	date := func(weekday int) string { return monday.AddDate(0, 0, weekday-1).Format(time.DateOnly) }
	// Объявления о переносах публикуются до начала недели: смещение от понедельника.
	at := func(offset, hour, minute int) time.Time {
		d := monday.AddDate(0, 0, offset)
		return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, msk)
	}

	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var gid int64
		if err := tx.QueryRow(ctx, `INSERT INTO groups (name, term_start, invite_code) VALUES ('ИКБО-11-24', $1::date, $2) RETURNING id`,
			fmt.Sprintf("%d-09-01", termYear(now)), DemoInvite).Scan(&gid); err != nil {
			return err
		}
		bump := func() (int64, error) {
			var v int64
			err := tx.QueryRow(ctx, `UPDATE groups SET version = version + 1 WHERE id = $1 RETURNING version`, gid).Scan(&v)
			return v, err
		}
		addUser := func(login, name, role string) (int64, error) {
			var uid int64
			if err := tx.QueryRow(ctx, `INSERT INTO users (login, name, password_hash) VALUES ($1, $2, $3) RETURNING id`,
				login, name, string(hash)).Scan(&uid); err != nil {
				return 0, err
			}
			seq, err := bump()
			if err != nil {
				return 0, err
			}
			_, err = tx.Exec(ctx, `INSERT INTO members (group_id, user_id, role, seq) VALUES ($1, $2, $3, $4)`, gid, uid, role, seq)
			return uid, err
		}

		starosta, err := addUser("starosta", "Анна Соколова", "starosta")
		if err != nil {
			return err
		}
		students := make([]int64, 0, len(demoStudents))
		for i, name := range demoStudents {
			login := fmt.Sprintf("student%02d", i)
			if i == 0 {
				login = "student"
			}
			uid, err := addUser(login, name, "student")
			if err != nil {
				return err
			}
			students = append(students, uid)
		}

		lessonIDs := make(map[string]int64)
		for _, l := range demoLessons {
			seq, err := bump()
			if err != nil {
				return err
			}
			var id int64
			if err := tx.QueryRow(ctx, `
				INSERT INTO lessons (group_id, weekday, pair, parity, subject, kind, room, teacher, seq)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
				gid, l.weekday, l.pair, l.parity, l.subject, l.kind, l.room, l.teacher, seq).Scan(&id); err != nil {
				return err
			}
			lessonIDs[fmt.Sprintf("%d/%d/%s", l.weekday, l.pair, l.parity)] = id
		}

		changes := []struct {
			key, on, action, room, newDate string
			newPair                        *int
			note                           string
		}{
			{"3/2/all", date(3), "cancel", "", "", nil, "Преподаватель на конференции"},
			{"4/4/all", date(4), "room", "И-102", "", nil, "В И-207 меняют проектор"},
			{"5/2/all", date(5), "move", "", date(6), ptr(3), "Перенос из-за дня открытых дверей"},
		}
		for _, c := range changes {
			seq, err := bump()
			if err != nil {
				return err
			}
			var newDate *string
			if c.newDate != "" {
				newDate = &c.newDate
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO lesson_changes (group_id, lesson_id, on_date, action, new_room, new_date, new_pair, note, seq)
				VALUES ($1, $2, $3::date, $4, $5, $6::date, $7, $8, $9)`,
				gid, lessonIDs[c.key], c.on, c.action, c.room, newDate, c.newPair, c.note, seq); err != nil {
				return err
			}
		}

		announcements := []struct {
			title, body       string
			pinned, important bool
			at                time.Time
			readers           int
		}{
			{"Расписание зимней сессии",
				"Учебный отдел выложил расписание экзаменов. Первый экзамен, базы данных, — 9 января в 10:00, аудитория А-124. Консультация накануне в 14:00.\n\nПроверьте у себя допуски: без зачёта по физкультуре к экзаменам не пустят.",
				true, true, at(-6, 18, 40), 19},
			{"Практики по дискретке в среду не будет",
				"Зуев Д. К. на конференции. Практику перенесут, новую дату сообщу отдельно. Домашнее задание остаётся прежним.",
				false, true, at(-1, 21, 5), 14},
			{"Практика по ТРПО в пятницу переносится на субботу",
				"В пятницу в корпусе И день открытых дверей. Практика пройдёт в субботу третьей парой, аудитория та же — И-205.",
				false, false, at(-3, 12, 30), 17},
			{"Справки для военкомата",
				"Кому нужна справка об обучении, напишите мне до четверга: ФИО и куда предоставлять. Заберу из деканата пачкой в пятницу.",
				false, false, at(-2, 9, 15), 22},
			{"Фото на студенческие билеты",
				"Тем, кто потерял студенческий: фотограф будет в холле корпуса А в понедельник с 12:00 до 15:00.",
				false, false, at(-9, 16, 0), 23},
		}
		for _, an := range announcements {
			seq, err := bump()
			if err != nil {
				return err
			}
			var aid int64
			if err := tx.QueryRow(ctx, `
				INSERT INTO announcements (group_id, author_id, title, body, pinned, important, created_at, updated_at, seq)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $7, $8) RETURNING id`,
				gid, starosta, an.title, an.body, an.pinned, an.important, an.at, seq).Scan(&aid); err != nil {
				return err
			}
			// Демо-студент (первый в списке) прочитал не всё, чтобы были непрочитанные.
			readers := students[len(students)-an.readers:]
			for _, uid := range readers {
				if _, err := tx.Exec(ctx, `INSERT INTO announcement_reads (announcement_id, user_id, group_id, read_at, seq)
					VALUES ($1, $2, $3, $4, $5)`, aid, uid, gid, an.at.Add(2*time.Hour), seq); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, `UPDATE announcements SET read_count = $2 WHERE id = $1`, aid, len(readers)); err != nil {
				return err
			}
		}

		deadlines := []struct {
			subject, title, details string
			due                     time.Time
			done                    bool
		}{
			{"Математический анализ", "Домашнее задание по главе 4", "Номера 4.12–4.30 из задачника, сдавать на практике.", day(-1, 9, 0), true},
			{"Дискретная математика", "Контрольная работа: графы", "Повторить эйлеровы и гамильтоновы циклы.", day(-3, 10, 40), true},
			{"Базы данных", "Лабораторная работа № 7", "Триггеры и представления. Отчёт загрузить в СДО.", day(2, 23, 59), false},
			{"Технологии разработки ПО", "Курсовая работа на проверку", "Пояснительная записка и ссылка на репозиторий.", day(5, 18, 0), false},
			{"Физика", "Отчёт по лабораторной № 5", "Маятник Обербека, графики в приложении.", day(8, 23, 59), false},
			{"История России", "Эссе о реформах 1860-х", "3–5 страниц, список литературы по ГОСТ.", day(12, 23, 59), false},
		}
		for _, d := range deadlines {
			seq, err := bump()
			if err != nil {
				return err
			}
			var did int64
			if err := tx.QueryRow(ctx, `INSERT INTO deadlines (group_id, subject, title, details, due_at, seq)
				VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, gid, d.subject, d.title, d.details, d.due, seq).Scan(&did); err != nil {
				return err
			}
			if d.done {
				if _, err := tx.Exec(ctx, `INSERT INTO deadline_marks (deadline_id, user_id, group_id, done, seq)
					VALUES ($1, $2, $3, true, $4)`, did, students[0], gid, seq); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func ptr[T any](v T) *T { return &v }

// termYear возвращает год начала текущего учебного года.
func termYear(now time.Time) int {
	if now.Month() >= time.September {
		return now.Year()
	}
	return now.Year() - 1
}
