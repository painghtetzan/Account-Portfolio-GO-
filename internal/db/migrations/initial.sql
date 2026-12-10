-- 1. Core Identity Table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Trading Sub-Accounts (1 user -> 1 'demo' + 1 'real')
CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type VARCHAR(10) NOT NULL CHECK (type IN ('demo', 'real')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_user_account_type UNIQUE (user_id, type)
);

-- 3. Multi-Currency Cash Wallets per Sub-Account
CREATE TABLE IF NOT EXISTS cash_balances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    currency CHAR(3) NOT NULL CHECK (currency IN ('USD', 'SGD')),
    balance_minor BIGINT NOT NULL DEFAULT 0 CHECK (balance_minor >= 0),
    available_minor BIGINT NOT NULL DEFAULT 0 CHECK (available_minor >= 0),
    reserved_minor BIGINT NOT NULL DEFAULT 0 CHECK (reserved_minor >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_account_currency UNIQUE (account_id, currency),
    CONSTRAINT chk_available_cash_minor CHECK (balance_minor >= reserved_minor),
    CONSTRAINT chk_cash_sum CHECK (balance_minor = available_minor + reserved_minor)
);

-- 4. Consolidated Asset Positions per Sub-Account
CREATE TABLE IF NOT EXISTS positions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    symbol VARCHAR(32) NOT NULL,
    asset_type VARCHAR(20) NOT NULL CHECK (asset_type IN ('STOCK', 'ETF', 'CRYPTO', 'FOREX', 'COMMODITY')),
    currency CHAR(3) NOT NULL CHECK (currency IN ('USD', 'SGD')),
    quantity NUMERIC(28, 8) NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    reserved_quantity NUMERIC(28, 8) NOT NULL DEFAULT 0 CHECK (reserved_quantity >= 0),
    avg_entry_price_minor BIGINT NOT NULL DEFAULT 0 CHECK (avg_entry_price_minor >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_account_symbol UNIQUE (account_id, symbol),
    CONSTRAINT chk_available_qty CHECK (quantity >= reserved_quantity)
);

-- 5. Orders per Sub-Account
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE RESTRICT,
    symbol VARCHAR(32) NOT NULL,
    asset_type VARCHAR(20) NOT NULL CHECK (asset_type IN ('STOCK', 'ETF', 'CRYPTO', 'FOREX', 'COMMODITY')),
    currency CHAR(3) NOT NULL CHECK (currency IN ('USD', 'SGD')),
    side VARCHAR(10) NOT NULL CHECK (side IN ('BUY', 'SELL')),
    order_type VARCHAR(16) NOT NULL CHECK (order_type IN ('MARKET', 'LIMIT')),
    limit_price_minor BIGINT CHECK (limit_price_minor IS NULL OR limit_price_minor > 0),
    quantity NUMERIC(28, 8) NOT NULL CHECK (quantity > 0),
    filled_quantity NUMERIC(28, 8) NOT NULL DEFAULT 0 CHECK (filled_quantity >= 0),
    filled_minor BIGINT NOT NULL DEFAULT 0 CHECK (filled_minor >= 0),
    avg_fill_price_minor BIGINT CHECK (avg_fill_price_minor IS NULL OR avg_fill_price_minor > 0),
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'PARTIALLY_FILLED', 'FILLED', 'CANCELLED', 'REJECTED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_filled_lte_qty CHECK (filled_quantity <= quantity)
);

-- 6. Order Execution Fills
CREATE TABLE IF NOT EXISTS order_fills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    quantity NUMERIC(28, 8) NOT NULL CHECK (quantity > 0),
    price_fill_at BIGINT NOT NULL CHECK (price_fill_at > 0),
    filled_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. FX Conversions per Sub-Account
CREATE TABLE IF NOT EXISTS fx_conversions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    from_currency CHAR(3) NOT NULL CHECK (from_currency IN ('USD', 'SGD')),
    to_currency CHAR(3) NOT NULL CHECK (to_currency IN ('USD', 'SGD')),
    from_amount_minor BIGINT NOT NULL CHECK (from_amount_minor > 0),
    to_amount_minor BIGINT NOT NULL CHECK (to_amount_minor > 0),
    fx_rate NUMERIC(18, 8) NOT NULL CHECK (fx_rate > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_different_currencies CHECK (from_currency <> to_currency)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_accounts_user_id ON accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_cash_balances_account_id ON cash_balances(account_id);
CREATE INDEX IF NOT EXISTS idx_positions_account_id ON positions(account_id);
CREATE INDEX IF NOT EXISTS idx_orders_account_status ON orders(account_id, status);
CREATE INDEX IF NOT EXISTS idx_order_fills_order_id ON order_fills(order_id);
CREATE INDEX IF NOT EXISTS idx_fx_conversions_account_id ON fx_conversions(account_id);