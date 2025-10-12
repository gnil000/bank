-- +goose Up
insert into currency(usd, rub, eur) values(100, 1, 200);
insert into user (username, email, hashed_password) values
  ("bobjackson", 'lookup@gmail.com', 'rh9sahf99129ahsf8has9f'),
  ("alexvisual", 'alexvisual@gmail.com', 'rwr124g23c214512414'),
  ("popsanmain", 'popsanmain@gmail.com', 'f12r1fw12412rw1qs2r3');
insert into wallet (balance, last_operation) values
  (1000, 'deposit'),
  (2500, 'deposit'),
  (500,  'withdraw'),
  (7500, 'deposit'),
  (300,  'withdraw');