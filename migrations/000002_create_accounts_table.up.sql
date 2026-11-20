CREATE TYPE user_account_provider AS ENUM ('credential', 'google');

CREATE TABLE IF NOT EXISTS accounts (
  id VARCHAR(36) PRIMARY KEY,
  user_id VARCHAR(36),
  provider user_account_provider NOT NULL,
  provider_id VARCHAR(255) NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  deleted_at TIMESTAMP NULL,

  CONSTRAINT fk_accounts_users 
      FOREIGN KEY (user_id) 
      REFERENCES users(id) 
      ON DELETE CASCADE 
      ON UPDATE CASCADE
);

