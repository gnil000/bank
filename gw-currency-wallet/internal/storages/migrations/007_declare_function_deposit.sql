-- +goose up
-- +goose statementbegin
create or replace function deposit_balance(u_id uuid, u_amount money, u_currency text) --numeric
returns void as $$
declare
    current_balance money; --numeric(20,2)
begin

    case u_currency
        when 'usd' then
            select usd into current_balance from wallet where user_id = u_id;
        when 'rub' then
            select rub into current_balance from wallet where user_id = u_id;
        when 'eur' then
            select eur into current_balance from wallet where user_id = u_id;
        else
            raise exception 'Unsupported currency: %', u_currency
                using errcode = '22023';
    end case;

    if current_balance is null then
        raise exception 'wallet with user_id % not found', u_id
            using errcode = 'P0002';
    end if;

    case u_currency
        when 'usd' then
            update wallet set usd = current_balance + u_amount, updated = now(), last_operation = 'deposit' where user_id = u_id;
        when 'rub' then
            update wallet set rub = current_balance + u_amount, updated = now(), last_operation = 'deposit' where user_id = u_id;
        when 'eur' then
            update wallet set eur = current_balance + u_amount, updated = now(), last_operation = 'deposit' where user_id = u_id;
    end case;

    return;
end;
$$ language plpgsql;
-- +goose statementend