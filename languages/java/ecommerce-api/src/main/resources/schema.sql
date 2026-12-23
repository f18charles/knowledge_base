-- Orders live in SQLite; items are a JSON array (see OrderRepository).
CREATE TABLE IF NOT EXISTS orders (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    status      TEXT    NOT NULL,
    total_cents INTEGER NOT NULL,
    items       TEXT    NOT NULL,
    created_at  TEXT    NOT NULL
);
