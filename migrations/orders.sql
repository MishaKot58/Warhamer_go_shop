CREATE TABLE orders (
    id INTEGER PRIMARY KEY,
    user_id INTEGER,
    full_name TEXT,
    phone TEXT,
    address TEXT,
    status TEXT DEFAULT 'new',
    total_amount INTEGER,
    created_at TEXT DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT DEFAULT CURRENT_TIMESTAMP
);
