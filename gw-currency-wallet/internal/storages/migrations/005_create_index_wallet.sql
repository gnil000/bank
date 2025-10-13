-- +goose Up
create unique index user_id_index on wallet(user_id);