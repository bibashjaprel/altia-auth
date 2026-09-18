-- Users table
create table users (
   id             serial primary key,
   email          varchar(255) unique not null,
   password_hash  text not null,
   name           varchar(255),
   role_id        int
      references roles ( id ),
   email_verified boolean default false,
   last_login_at  timestamp,
   created_at     timestamp default now(),
   updated_at     timestamp default now()
);

-- Roles table
create table roles (
   id          serial primary key,
   name        varchar(50) unique not null,
   permissions jsonb default '[]',
   created_at  timestamp default now()
);

-- Tokens table (refresh tokens)
create table tokens (
   id         serial primary key,
   user_id    int
      references users ( id ),
   token      text not null,
   expires_at timestamp not null,
   revoked    boolean default false,
   created_at timestamp default now()
);

create index idx_tokens_token on tokens ( token );

-- API keys table
create table api_keys (
   id             serial primary key,
   developer_name varchar(255),
   key            varchar(255) unique not null,
   rate_limit     int default 1000,
   created_at     timestamp default now(),
   expires_at     timestamp
);

-- Password reset tokens
create table password_resets (
   id         serial primary key,
   user_id    int
      references users ( id ),
   token      text not null,
   expires_at timestamp not null,
   used       boolean default false,
   created_at timestamp default now()
);
