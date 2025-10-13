-- +goose Up
create table if not exists users (
    id uuid default gen_random_uuid() primary key,
    username text unique,
    email text unique,
    hashed_password text
);