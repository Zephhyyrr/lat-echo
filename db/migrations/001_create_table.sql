-- +migrate Up
CREATE TABLE authors (
    id SERIAL PRIMARY KEY,
    name TEXT,
    country TEXT
);

CREATE TABLE books (
    id SERIAL PRIMARY KEY,
    name TEXT,
    author_id INT,
    CONSTRAINT book_to_author FOREIGN KEY (author_id) REFERENCES authors(id) ON DELETE CASCADE
);

-- +migrate Down
DROP TABLE books;
DROP TABLE authors;
