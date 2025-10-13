-- +goose Up
create table if not exists currency (
    id uuid default gen_random_uuid() primary key,
    usd numeric(20,2),
    rub numeric(20,2),
    eur numeric(20,2)
);