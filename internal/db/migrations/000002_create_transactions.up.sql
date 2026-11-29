-- Create the checkbook_transactions table
CREATE TABLE checkbook_transactions (
    id                TEXT PRIMARY KEY,
    date              DATE NOT NULL,
    memo              TEXT,
    amount            NUMERIC NOT NULL,
    category          TEXT,
    line_item_id      TEXT,
    line_item         TEXT,
    line_item_balance NUMERIC,
    reconciled        BOOLEAN NOT NULL DEFAULT FALSE,
    account_id        TEXT,
    location_id       TEXT
);
