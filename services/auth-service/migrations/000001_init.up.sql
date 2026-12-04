CREATE TABLE IF NOT EXISTS auth(
    id SERIAL PRIMARY KEY,
    login VARCHAR(40) UNIQUE NOT NULL,
    password TEXT NOT NULL,
    role VARCHAR(10) NOT NULL CHECK(role IN ('User', 'Admin'))
);
