CREATE TABLE IF NOT EXISTS user_items(
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL, 
    version INT NOT NULL DEFAULT 1,

    item_name VARCHAR(256) NOT NULL CHECK (LENGTH(item_name) BETWEEN 10 AND 256),
    site_name VARCHAR(128) NOT NULL CHECK (LENGTH(site_name) >= 2),
    price NUMERIC(8, 2) NOT NULL CHECK(price >= 0),
    quantity INT NOT NULL,
    avg_price NUMERIC(12, 2) NOT NULL DEFAULT 0.00 CHECK(avg_price >= 0),
    roi NUMERIC(8, 2) NOT NULL DEFAULT 0.00,
    status VARCHAR(20) NOT NULL DEFAULT 'in_inventory'
        CHECK(status IN ('in_inventory', 'sold')),
    
    sale_price NUMERIC(8, 2) CHECK(sale_price >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sold_at TIMESTAMPTZ DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS idx_user_inventory
ON user_items(user_id)
WHERE status = 'in_inventory'