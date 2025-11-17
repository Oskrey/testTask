-- +goose Up
-- +goose StatementBegin
begin;
create table users(
    id          serial primary key,
    Name        varchar not null,
    created_at  TIMESTAMP default NOW()
);

create table questions(
    id          serial primary key,
    text        varchar not null ,
    created_at  TIMESTAMP default NOW()
);

create table if not exists answers(
    id          serial primary key,
    question_id integer references questions(id) on delete cascade,
    user_id     int references users(id),
    text        varchar not null,
    created_at  TIMESTAMP default NOW()
);

COMMIT;
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
drop table if exists answers;
drop table if exists questions;
drop table if exists users
-- +goose StatementEnd