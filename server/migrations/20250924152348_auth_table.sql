-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
-- +goose StatementEnd
create table users (
  id serial primary key,
  firstname varchar(50) not null,
  lastname varchar(50) not null,
  email varchar(255) not null unique,
  password_hash text not null,
  is_verified boolean default false,
  created_at timestamp default current_timestamp,
  updated_at timestamp
);

create index users_email_idx on users(email);

create table refresh_token(
  id serial primary key,
  token_hash text not null,
  revoked boolean,
  expires_at timestamp,
  user_id integer references users(id)
);

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
