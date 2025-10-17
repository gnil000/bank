-- +goose up
-- +goose statementbegin
create or replace function withdraw_balance(u_id uuid, u_amount numeric, rate numeric, u_from_currency text, u_to_currency text)
returns wallet as $$
declare
    current_balance numeric;
    result wallet;
begin

    case u_from_currency
        when 'USD' then
            select usd into current_balance from wallet where user_id = u_id;
        when 'RUB' then
            select rub into current_balance from wallet where user_id = u_id;
        when 'EUR' then
            select eur into current_balance from wallet where user_id = u_id;
        else
            raise exception 'Unsupported currency: %', u_from_currency
                using errcode = '22023';
    end case;

    if current_balance is null then
        raise exception 'wallet with user_id % not found', u_id
            using errcode = 'P0002';
    end if;

    if current_balance - u_amount < 0 then 
        raise exception 'not enough balance';
    end if;

    case u_from_currency
        when 'USD' then
            update wallet set usd = current_balance - u_amount where user_id = u_id;
        when 'RUB' then
            update wallet set rub = current_balance - u_amount where user_id = u_id;
        when 'EUR' then
            update wallet set eur = current_balance - u_amount where user_id = u_id;
        else
            raise exception 'Unsupported currency: %', u_from_currency
                using errcode = '22023';
    end case;

    case u_to_currency
        when 'USD' then
            update wallet set usd = u_amount * rate, updated = now(), last_operation = format('exchange from %s to %s', u_from_currency, 'usd') where user_id = u_id;
        when 'RUB' then
            update wallet set rub = u_amount * rate, updated = now(), last_operation = format('exchange from %s to %s', u_from_currency, 'rub') where user_id = u_id;
        when 'EUR' then
            update wallet set eur = u_amount * rate, updated = now(), last_operation = format('exchange from %s to %s', u_from_currency, 'eur') where user_id = u_id;
    end case;

    select * into result from wallet where user_id = u_id;
    return result;
end;
$$ language plpgsql;
-- +goose statementend