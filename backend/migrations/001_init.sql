-- Пара: начальная схема.
-- У каждой группы свой счётчик версий (groups.version). Любая запись в данные
-- группы сначала увеличивает его и сохраняет полученное число в поле seq
-- изменённой строки. Клиент запоминает последнюю версию и при синхронизации
-- получает только строки с seq больше неё.

CREATE TABLE groups (
    id          bigserial PRIMARY KEY,
    name        text        NOT NULL,
    term_start  date        NOT NULL,
    invite_code text        NOT NULL UNIQUE,
    version     bigint      NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id            bigserial PRIMARY KEY,
    login         text        NOT NULL UNIQUE,
    name          text        NOT NULL,
    password_hash text        NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash bytea       PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user ON sessions (user_id);

CREATE TABLE members (
    group_id  bigint      NOT NULL REFERENCES groups ON DELETE CASCADE,
    user_id   bigint      NOT NULL REFERENCES users ON DELETE CASCADE,
    role      text        NOT NULL CHECK (role IN ('starosta', 'student')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    seq       bigint      NOT NULL,
    PRIMARY KEY (group_id, user_id)
);
CREATE INDEX members_user ON members (user_id);
CREATE INDEX members_sync ON members (group_id, seq);

CREATE TABLE lessons (
    id       bigserial PRIMARY KEY,
    group_id bigint   NOT NULL REFERENCES groups ON DELETE CASCADE,
    weekday  smallint NOT NULL CHECK (weekday BETWEEN 1 AND 6),
    pair     smallint NOT NULL CHECK (pair BETWEEN 1 AND 7),
    parity   text     NOT NULL CHECK (parity IN ('all', 'odd', 'even')),
    subject  text     NOT NULL,
    kind     text     NOT NULL CHECK (kind IN ('lecture', 'practice', 'lab')),
    room     text     NOT NULL DEFAULT '',
    teacher  text     NOT NULL DEFAULT '',
    seq      bigint   NOT NULL,
    deleted  boolean  NOT NULL DEFAULT false
);
CREATE INDEX lessons_sync ON lessons (group_id, seq);

CREATE TABLE lesson_changes (
    id        bigserial PRIMARY KEY,
    group_id  bigint   NOT NULL REFERENCES groups ON DELETE CASCADE,
    lesson_id bigint   NOT NULL REFERENCES lessons ON DELETE CASCADE,
    on_date   date     NOT NULL,
    action    text     NOT NULL CHECK (action IN ('cancel', 'room', 'move')),
    new_room  text     NOT NULL DEFAULT '',
    new_date  date,
    new_pair  smallint CHECK (new_pair BETWEEN 1 AND 7),
    note      text     NOT NULL DEFAULT '',
    seq       bigint   NOT NULL,
    deleted   boolean  NOT NULL DEFAULT false
);
CREATE INDEX lesson_changes_sync ON lesson_changes (group_id, seq);

CREATE TABLE announcements (
    id         bigserial PRIMARY KEY,
    group_id   bigint      NOT NULL REFERENCES groups ON DELETE CASCADE,
    author_id  bigint      NOT NULL REFERENCES users,
    title      text        NOT NULL,
    body       text        NOT NULL DEFAULT '',
    pinned     boolean     NOT NULL DEFAULT false,
    important  boolean     NOT NULL DEFAULT false,
    read_count integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    seq        bigint      NOT NULL,
    deleted    boolean     NOT NULL DEFAULT false
);
CREATE INDEX announcements_sync ON announcements (group_id, seq);

CREATE TABLE announcement_reads (
    announcement_id bigint      NOT NULL REFERENCES announcements ON DELETE CASCADE,
    user_id         bigint      NOT NULL REFERENCES users ON DELETE CASCADE,
    group_id        bigint      NOT NULL REFERENCES groups ON DELETE CASCADE,
    read_at         timestamptz NOT NULL DEFAULT now(),
    seq             bigint      NOT NULL,
    PRIMARY KEY (announcement_id, user_id)
);
CREATE INDEX announcement_reads_sync ON announcement_reads (group_id, user_id, seq);

CREATE TABLE deadlines (
    id       bigserial PRIMARY KEY,
    group_id bigint      NOT NULL REFERENCES groups ON DELETE CASCADE,
    subject  text        NOT NULL DEFAULT '',
    title    text        NOT NULL,
    details  text        NOT NULL DEFAULT '',
    due_at   timestamptz NOT NULL,
    seq      bigint      NOT NULL,
    deleted  boolean     NOT NULL DEFAULT false
);
CREATE INDEX deadlines_sync ON deadlines (group_id, seq);

CREATE TABLE deadline_marks (
    deadline_id bigint  NOT NULL REFERENCES deadlines ON DELETE CASCADE,
    user_id     bigint  NOT NULL REFERENCES users ON DELETE CASCADE,
    group_id    bigint  NOT NULL REFERENCES groups ON DELETE CASCADE,
    done        boolean NOT NULL,
    seq         bigint  NOT NULL,
    PRIMARY KEY (deadline_id, user_id)
);
CREATE INDEX deadline_marks_sync ON deadline_marks (group_id, user_id, seq);
