CREATE TABLE urls(
    short text primary key,
    original text unique not null
);