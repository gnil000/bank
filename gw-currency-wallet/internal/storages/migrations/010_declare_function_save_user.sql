-- +goose up
-- +goose statementbegin
create or replace function create_user(u_username text, u_email text, hash_pass text)
returns void as $$
declare
    result_user_id uuid;
begin

    insert into users(username, email, hashed_password) values(u_username, u_email, hash_pass);
    select id into result_user_id from users where username = u_username;
    insert into wallet (user_id, usd, rub, eur, last_operation) values(result_user_id, 0, 0, 0, 'create wallet');

    return;
end;
$$ language plpgsql;
-- +goose statementend