-- +goose up
-- +goose statementbegin
create or replace function withdraw_balance(u_id uuid, u_amount numeric, u_currency text)
returns wallet as $$
declare
    current_balance numeric;
    after_balance numeric;
    result wallet;
begin

    case u_currency
        when 'USD' then
            select usd into current_balance from wallet where user_id = u_id;
        when 'RUB' then
            select rub into current_balance from wallet where user_id = u_id;
        when 'EUR' then
            select eur into current_balance from wallet where user_id = u_id;
        else
            raise exception 'unsupported currency: %', u_currency
                using errcode = '22023';
    end case;

    if current_balance is null then
        raise exception 'wallet with user_id % not found', u_id
            using errcode = 'P0002';
    end if;

    after_balance = current_balance - u_amount;

    if after_balance < 0 then 
        raise exception 'not enough balance';
    end if;

    case u_currency
        when 'USD' then
            update wallet set usd = after_balance, updated = now(), last_operation = 'withdraw' where user_id = u_id;
        when 'RUB' then
            update wallet set rub = after_balance, updated = now(), last_operation = 'withdraw' where user_id = u_id;
        when 'EUR' then
            update wallet set eur = after_balance, updated = now(), last_operation = 'withdraw' where user_id = u_id;
    end case;

    select * into result from wallet where user_id = u_id;
    return result;
end;
$$ language plpgsql;
-- +goose statementend