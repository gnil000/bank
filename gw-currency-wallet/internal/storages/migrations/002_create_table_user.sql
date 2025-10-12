-- +goose Up
create table if not exists users (
    id uuid default gen_random_uuid() primary key,
    username text,
    email text,
    hashed_password text
);