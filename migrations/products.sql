CREATE TABLE products (
    id INTEGER PRIMARY KEY,
    name TEXT,
    price INTEGER,
    stock INTEGER,
    category_id INTEGER,
    description TEXT DEFAULT '',
    image_url TEXT DEFAULT ''
);
