CREATE TABLE institutions (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  country TEXT NOT NULL,
  type TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL
);

CREATE TABLE accounts (
  id TEXT PRIMARY KEY,
  institution_id TEXT NOT NULL REFERENCES institutions(id),
  owner TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL
);

CREATE TABLE balances (
  account_id TEXT NOT NULL REFERENCES accounts(id),
  currency TEXT NOT NULL,
  amount NUMERIC(18,2) NOT NULL,
  PRIMARY KEY (account_id, currency)
);

CREATE TABLE transfers (
  id TEXT PRIMARY KEY,
  source_account_id TEXT NOT NULL REFERENCES accounts(id),
  destination_account_id TEXT NOT NULL REFERENCES accounts(id),
  source_currency TEXT NOT NULL,
  destination_currency TEXT NOT NULL,
  source_amount NUMERIC(18,2) NOT NULL,
  destination_amount NUMERIC(18,2) NOT NULL,
  fx_rate NUMERIC(18,6) NOT NULL,
  route TEXT NOT NULL,
  fee NUMERIC(18,2) NOT NULL,
  status TEXT NOT NULL,
  failure_reason TEXT,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL
);

CREATE TABLE ledger_entries (
  id TEXT PRIMARY KEY,
  transfer_id TEXT NOT NULL REFERENCES transfers(id),
  account_id TEXT NOT NULL REFERENCES accounts(id),
  currency TEXT NOT NULL,
  delta NUMERIC(18,2) NOT NULL,
  description TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL
);
