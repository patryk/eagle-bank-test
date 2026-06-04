-- +goose Up
-- +goose StatementBegin

CREATE TABLE users (
    id VARCHAR(32) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    line1 VARCHAR(255) NOT NULL,
    line2 VARCHAR(255),
    line3 VARCHAR(255),
    town VARCHAR(255) NOT NULL,
    county VARCHAR(255) NOT NULL,
    postcode VARCHAR(20) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Active users must have unique emails
CREATE UNIQUE INDEX idx_users_email_active ON users(email) WHERE NOT deleted;

CREATE TABLE accounts (
    account_number VARCHAR(8) PRIMARY KEY,
    user_id VARCHAR(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sort_code VARCHAR(8) NOT NULL DEFAULT '10-10-10',
    name VARCHAR(255) NOT NULL,
    account_type VARCHAR(32) NOT NULL,
    balance NUMERIC(12, 2) NOT NULL DEFAULT 0.00,
    currency VARCHAR(3) NOT NULL DEFAULT 'GBP',
    deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE transactions (
    id VARCHAR(32) PRIMARY KEY,
    account_number VARCHAR(8) NOT NULL REFERENCES accounts(account_number) ON DELETE CASCADE,
    user_id VARCHAR(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount NUMERIC(12, 2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'GBP',
    type VARCHAR(16) NOT NULL CHECK (type IN ('deposit', 'withdrawal')),
    reference VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
CREATE INDEX idx_transactions_account_number ON transactions(account_number);

-- Block DELETE and UPDATE statements on the transactions table
CREATE OR REPLACE FUNCTION block_transaction_update()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Transactions cannot be modified via SQL in Eagle Bank!';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_block_transaction_update
BEFORE UPDATE ON transactions
FOR EACH ROW
EXECUTE FUNCTION block_transaction_update();

CREATE OR REPLACE FUNCTION block_transaction_delete()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Transactions cannot be deleted via SQL in Eagle Bank!';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_block_transaction_delete
BEFORE DELETE ON transactions
FOR EACH ROW
EXECUTE FUNCTION block_transaction_delete();

CREATE OR REPLACE FUNCTION block_user_delete()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Users cannot be deleted via SQL in Eagle Bank!';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_block_user_delete
BEFORE DELETE ON users
FOR EACH ROW
EXECUTE FUNCTION block_user_delete();

CREATE OR REPLACE FUNCTION block_account_delete()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Accounts cannot be deleted via SQL in Eagle Bank!';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_block_account_delete
BEFORE DELETE ON accounts
FOR EACH ROW
EXECUTE FUNCTION block_account_delete();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_block_transaction_update ON transactions;
DROP FUNCTION IF EXISTS block_transaction_update;
DROP TRIGGER IF EXISTS trg_block_transaction_delete ON transactions;
DROP FUNCTION IF EXISTS block_transaction_delete;
DROP TRIGGER IF EXISTS trg_block_user_delete ON users;
DROP FUNCTION IF EXISTS block_user_delete;
DROP TRIGGER IF EXISTS trg_block_account_delete ON accounts;
DROP FUNCTION IF EXISTS block_account_delete;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS users;

-- +goose StatementEnd
