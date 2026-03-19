CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(64) NOT NULL UNIQUE,
    password TEXT NOT NULL
);

CREATE INDEX idx_users_login ON users(login);
