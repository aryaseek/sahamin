-- Schema aplikasi analisis saham (DEMO, data dummy)
-- Idempotent: aman dijalankan berkali-kali.

-- 1. users
CREATE TABLE IF NOT EXISTS users (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_lowercase CHECK (email = lower(email))
);

-- 2. stocks (master emiten)
CREATE TABLE IF NOT EXISTS stocks (
    code       TEXT    PRIMARY KEY,
    name       TEXT    NOT NULL,
    sector     TEXT    NOT NULL DEFAULT '',
    has_prices BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT stocks_code_uppercase CHECK (code = upper(code))
);

-- 3. prices (OHLCV harian, harga rupiah bulat, volume dalam lot)
CREATE TABLE IF NOT EXISTS prices (
    stock_code TEXT   NOT NULL REFERENCES stocks(code) ON DELETE CASCADE,
    trade_date DATE   NOT NULL,
    open       INTEGER NOT NULL,
    high       INTEGER NOT NULL,
    low        INTEGER NOT NULL,
    close      INTEGER NOT NULL,
    volume     BIGINT  NOT NULL,
    PRIMARY KEY (stock_code, trade_date),
    CONSTRAINT prices_positive   CHECK (low > 0 AND volume >= 0),
    CONSTRAINT prices_high_valid CHECK (high >= low AND high >= open AND high >= close),
    CONSTRAINT prices_low_valid  CHECK (low <= open AND low <= close)
);

-- 4. watchlist (satu per user)
CREATE TABLE IF NOT EXISTS watchlist (
    user_id    BIGINT      NOT NULL REFERENCES users(id)       ON DELETE CASCADE,
    stock_code TEXT        NOT NULL REFERENCES stocks(code)    ON DELETE CASCADE,
    added_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, stock_code)
);

-- 5. brokers (master kode broker)
CREATE TABLE IF NOT EXISTS brokers (
    code     TEXT PRIMARY KEY,
    name     TEXT NOT NULL,
    category TEXT NOT NULL,
    CONSTRAINT brokers_category_valid CHECK (category IN ('asing', 'lokal', 'pemerintah'))
);

-- 6. broker_activity (bandarmologi, mock)
-- FK ke prices supaya aktivitas broker hanya bisa ada di hari yang punya harga.
CREATE TABLE IF NOT EXISTS broker_activity (
    stock_code     TEXT    NOT NULL,
    trade_date     DATE    NOT NULL,
    broker_code    TEXT    NOT NULL REFERENCES brokers(code),
    buy_lot        BIGINT  NOT NULL DEFAULT 0,
    sell_lot       BIGINT  NOT NULL DEFAULT 0,
    buy_avg_price  INTEGER,
    sell_avg_price INTEGER,
    PRIMARY KEY (stock_code, trade_date, broker_code),
    FOREIGN KEY (stock_code, trade_date)
        REFERENCES prices(stock_code, trade_date) ON DELETE CASCADE,
    CONSTRAINT broker_activity_lot_valid CHECK (buy_lot >= 0 AND sell_lot >= 0)
);

