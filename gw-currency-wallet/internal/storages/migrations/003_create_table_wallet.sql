-- +goose Up
create table if not exists wallet (
    id uuid default gen_random_uuid() primary key,
    user_id uuid references users(id),
    usd money,
    rub money,
    eur money,
    created timestamp not null default now(),
    updated timestamp not null default now(),
    last_operation text
);