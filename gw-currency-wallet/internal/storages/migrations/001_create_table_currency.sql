-- +goose Up
create table if not exists currency (
    id uuid default gen_random_uuid() primary key,
    usd money,
    rub money,
    eur money
);