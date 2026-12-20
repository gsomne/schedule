"""Сравнивает объём и время ответа при полной и разностной синхронизации.

Скрипт сам создаёт на запущенном сервере несколько групп разного размера
(25 участников, 17 пар, N объявлений и N/2 дедлайнов), а затем для каждой
измеряет:
  * полную выгрузку (since=0);
  * дельту после одного нового объявления;
  * дельту после отметки «прочитано» другим студентом;
  * повторный запрос без изменений с If-None-Match (ответ 304).

Запуск:  python sync_payload.py [http://localhost:8080] [results_sync.json]
"""

import gzip
import json
import random
import statistics
import string
import sys
import time

import httpx

BASE = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080"
OUT = sys.argv[2] if len(sys.argv) > 2 else "results_sync.json"
SIZES = [10, 50, 100, 200, 400]
STUDENTS = 24
TIMING_RUNS = 60
RUN_ID = "".join(random.choices(string.ascii_lowercase, k=5))

SUBJECTS = ["Математический анализ", "Базы данных", "Физика", "Технологии разработки ПО",
            "Дискретная математика", "Иностранный язык", "История России"]
# Тексты объявлений собираются из случайных фраз, чтобы сжатие не получало
# преимущества от одинаковых строк, которых в живой группе не бывает.
PHRASES = [
    "Консультация переносится на {d} декабря, начало в {h}:00.",
    "Принесите черновики отчётов и зачётные книжки.",
    "Если не успеваете, напишите мне до {d}-го, договоримся с преподавателем.",
    "Аудитория изменилась: теперь {r}.",
    "Списки на пересдачу висят у деканата, проверьте себя.",
    "Кто ещё не сдал деньги на печать методичек, подойдите на большой перемене.",
    "Ссылка на запись лекции лежит в общем чате, пароль прежний.",
    "Пропуск без справки будет считаться неявкой, преподаватель предупредил.",
    "Электронный журнал обновили, баллы за контрольную уже стоят.",
    "В {h}:30 собрание старост, после него расскажу подробности.",
    "Материалы к семинару скинула в облако, папка «Неделя {w}».",
    "Не забудьте записаться на физкультуру до конца недели.",
]


def body(rng: random.Random) -> str:
    parts = rng.sample(PHRASES, rng.randint(2, 4))
    return " ".join(p.format(d=rng.randint(1, 28), h=rng.randint(9, 18), r=f"И-{rng.randint(100, 330)}",
                             w=rng.randint(1, 17)) for p in parts)


def client() -> httpx.Client:
    return httpx.Client(base_url=BASE, timeout=30)


def register(c: httpx.Client, login: str, name: str) -> None:
    r = c.post("/api/auth/register", json={"login": login, "name": name, "password": "bench-pass"})
    r.raise_for_status()


def sync(c: httpx.Client, gid: int, since: int, etag: str | None = None):
    headers = {"Accept-Encoding": "identity"}
    if etag:
        headers["If-None-Match"] = etag
    r = c.get(f"/api/groups/{gid}/sync", params={"since": since}, headers=headers)
    return r


def sizes(raw: bytes) -> dict:
    return {"raw": len(raw), "gzip": len(gzip.compress(raw, compresslevel=6))}


def median_ms(fn) -> float:
    for _ in range(5):
        fn()
    samples = []
    for _ in range(TIMING_RUNS):
        t = time.perf_counter()
        fn()
        samples.append((time.perf_counter() - t) * 1000)
    return round(statistics.median(samples), 2)


def main() -> None:
    starosta = client()
    register(starosta, f"bench_{RUN_ID}_st", "Староста Замеров")
    students = []
    for i in range(STUDENTS):
        c = client()
        register(c, f"bench_{RUN_ID}_{i:02d}", f"Студент Номер{i:02d}")
        students.append(c)
    reader, other = students[0], students[1]

    rng = random.Random(2026)
    results = []
    for n in SIZES:
        g = starosta.post("/api/groups", json={"name": f"Замер {n}", "term_start": "2026-09-01"}).json()
        gid = g["group_id"]
        code = starosta.get(f"/api/groups/{gid}/sync").json()["group"]["invite_code"]
        for s in students:
            s.post("/api/groups/join", json={"code": code}).raise_for_status()
        for wd in range(1, 7):
            for pair in range(1, 4):
                if wd == 6 and pair == 3:
                    continue
                starosta.post(f"/api/groups/{gid}/lessons", json={
                    "weekday": wd, "pair": pair, "parity": "all", "kind": "lecture",
                    "subject": SUBJECTS[(wd + pair) % len(SUBJECTS)], "room": f"А-{100 + wd * 10 + pair}",
                    "teacher": "Иванова А. А."}).raise_for_status()
        for i in range(n):
            starosta.post(f"/api/groups/{gid}/announcements", json={
                "title": f"{rng.choice(SUBJECTS)}: новости, выпуск {i + 1}", "body": body(rng), "pinned": False, "important": i % 7 == 0,
            }).raise_for_status()
            if i % 2 == 0:
                starosta.post(f"/api/groups/{gid}/deadlines", json={
                    "subject": SUBJECTS[i % len(SUBJECTS)], "title": f"Лабораторная работа № {i // 2 + 1}",
                    "details": "Отчёт загрузить в СДО.", "due_at": "2026-12-25T20:59:00Z",
                }).raise_for_status()

        full = sync(reader, gid, 0)
        cursor = full.json()["cursor"]
        full_bytes = sizes(full.content)
        full_ms = median_ms(lambda: sync(reader, gid, 0))

        # Одно новое объявление.
        starosta.post(f"/api/groups/{gid}/announcements", json={
            "title": "Новое объявление", "body": body(rng), "pinned": False, "important": False}).raise_for_status()
        d1 = sync(reader, gid, cursor)
        d1_body = d1.json()
        d1_bytes = sizes(d1.content)
        d1_ms = median_ms(lambda: sync(reader, gid, cursor))
        cursor = d1_body["cursor"]

        # Другой студент прочитал объявление: у читающего меняется только счётчик.
        other.put(f"/api/groups/{gid}/announcements/{d1_body['announcements'][0]['id']}/read", json={}).raise_for_status()
        d2 = sync(reader, gid, cursor)
        d2_bytes = sizes(d2.content)
        cursor = d2.json()["cursor"]
        etag = d2.headers["ETag"]

        # Ничего не изменилось.
        nm = sync(reader, gid, cursor, etag)
        assert nm.status_code == 304, nm.status_code
        nm_ms = median_ms(lambda: sync(reader, gid, cursor, etag))

        row = {
            "announcements": n, "deadlines": (n + 1) // 2, "lessons": 17, "members": STUDENTS + 1,
            "full": {**full_bytes, "ms": full_ms},
            "delta_new_announcement": {**d1_bytes, "ms": d1_ms},
            "delta_read_mark": d2_bytes,
            "not_modified": {"raw": 0, "gzip": 0, "ms": nm_ms},
        }
        results.append(row)
        print(f"N={n:4d}: полная {full_bytes['raw'] / 1024:7.1f} КБ ({full_bytes['gzip'] / 1024:5.1f} КБ gzip, {full_ms} мс); "
              f"дельта {d1_bytes['raw']} Б ({d1_bytes['gzip']} Б gzip, {d1_ms} мс); "
              f"отметка {d2_bytes['raw']} Б; 304 за {nm_ms} мс")

    json.dump({"base": BASE, "runs": TIMING_RUNS, "results": results}, open(OUT, "w", encoding="utf-8"),
              ensure_ascii=False, indent=2)
    print(f"Сохранено в {OUT}")


if __name__ == "__main__":
    main()
