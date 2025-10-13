-- +goose Up
create table if not exists wallet (
    id uuid default gen_random_uuid() primary key,
    user_id uuid references users(id),
    usd numeric(20,2),
    rub numeric(20,2),
    eur numeric(20,2),
    created timestamp not null default now(),
    updated timestamp not null default now(),
    last_operation text
);