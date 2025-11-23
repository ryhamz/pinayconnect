-- +migrate Up
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TYPE gender AS ENUM ('male', 'female');
CREATE TYPE moderation_status AS ENUM ('pending', 'approved', 'rejected');
CREATE TYPE subscription_status AS ENUM ('none', 'active', 'canceled', 'expired');
CREATE TYPE report_status AS ENUM ('open', 'reviewing', 'resolved', 'dismissed');

CREATE TABLE users (
  id                   BIGSERIAL PRIMARY KEY,
  email                CITEXT UNIQUE NOT NULL,
  password_hash        TEXT,
  first_name           TEXT NOT NULL,
  gender               gender NOT NULL,
  looking_for          gender NOT NULL,
  age                  SMALLINT NOT NULL,
  country_code         VARCHAR(2) NOT NULL,
  region               TEXT,
  is_email_verified    BOOLEAN NOT NULL DEFAULT FALSE,
  is_premium           BOOLEAN NOT NULL DEFAULT FALSE,
  subscription_status  subscription_status NOT NULL DEFAULT 'none',
  premium_expires_at   TIMESTAMPTZ,
  last_seen_at         TIMESTAMPTZ,
  tos_accepted_at      TIMESTAMPTZ NOT NULL,
  is_admin             BOOLEAN NOT NULL DEFAULT FALSE,
  created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_country_region ON users (country_code, region);
CREATE INDEX idx_users_gender_looking_for ON users (gender, looking_for);
CREATE INDEX idx_users_last_seen ON users (last_seen_at);

CREATE TABLE auth_identities (
  id             BIGSERIAL PRIMARY KEY,
  user_id        BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  provider       TEXT NOT NULL,
  provider_id    TEXT NOT NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (provider, provider_id),
  UNIQUE (user_id, provider)
);

CREATE TABLE email_verifications (
  id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token       TEXT NOT NULL,
  expires_at  TIMESTAMPTZ NOT NULL,
  used_at     TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (token)
);

CREATE TABLE password_resets (
  id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token       TEXT NOT NULL,
  expires_at  TIMESTAMPTZ NOT NULL,
  used_at     TIMESTAMPTZ,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (token)
);

CREATE TABLE user_photos (
  id                  BIGSERIAL PRIMARY KEY,
  user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  url                 TEXT NOT NULL,
  is_primary          BOOLEAN NOT NULL DEFAULT FALSE,
  sort_order          SMALLINT NOT NULL DEFAULT 0,
  moderation_status   moderation_status NOT NULL DEFAULT 'approved',
  moderation_reason   TEXT,
  is_visible          BOOLEAN NOT NULL DEFAULT TRUE,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE conversations (
  id               BIGSERIAL PRIMARY KEY,
  user1_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  user2_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  last_message_at  TIMESTAMPTZ,
  last_message_id  BIGINT
);

ALTER TABLE conversations
  ADD CONSTRAINT conversations_user_pair_unique
  UNIQUE (LEAST(user1_id, user2_id), GREATEST(user1_id, user2_id));

CREATE TABLE messages (
  id                   BIGSERIAL PRIMARY KEY,
  conversation_id      BIGINT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
  sender_id            BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  recipient_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  body                 TEXT NOT NULL,
  created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  read_at              TIMESTAMPTZ,
  deleted_for_sender   BOOLEAN NOT NULL DEFAULT FALSE,
  deleted_for_recipient BOOLEAN NOT NULL DEFAULT FALSE
);

ALTER TABLE conversations
  ADD CONSTRAINT conversations_last_message_fk
  FOREIGN KEY (last_message_id) REFERENCES messages(id);

CREATE TABLE chat_rooms (
  id          BIGSERIAL PRIMARY KEY,
  name        TEXT NOT NULL,
  slug        TEXT UNIQUE NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE chat_room_messages (
  id          BIGSERIAL PRIMARY KEY,
  room_id     BIGINT NOT NULL REFERENCES chat_rooms(id) ON DELETE CASCADE,
  sender_id   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  body        TEXT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO chat_rooms (name, slug) VALUES ('General', 'general') ON CONFLICT DO NOTHING;

CREATE TABLE subscriptions (
  id                     BIGSERIAL PRIMARY KEY,
  user_id                BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  stripe_customer_id     TEXT NOT NULL,
  stripe_subscription_id TEXT,
  stripe_price_id        TEXT NOT NULL,
  currency               TEXT NOT NULL,
  amount_cents           INTEGER NOT NULL,
  status                 subscription_status NOT NULL,
  current_period_start   TIMESTAMPTZ,
  current_period_end     TIMESTAMPTZ,
  cancel_at              TIMESTAMPTZ,
  canceled_at            TIMESTAMPTZ,
  created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE blocks (
  id          BIGSERIAL PRIMARY KEY,
  blocker_id  BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  blocked_id  BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (blocker_id, blocked_id)
);

CREATE TABLE reports (
  id               BIGSERIAL PRIMARY KEY,
  reporter_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  reported_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  message_id       BIGINT REFERENCES messages(id) ON DELETE SET NULL,
  reason           TEXT NOT NULL,
  status           report_status NOT NULL DEFAULT 'open',
  admin_notes      TEXT,
  handled_by       BIGINT REFERENCES users(id),
  handled_at       TIMESTAMPTZ,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE audit_log (
  id          BIGSERIAL PRIMARY KEY,
  user_id     BIGINT REFERENCES users(id),
  action      TEXT NOT NULL,
  metadata    JSONB,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +migrate Down
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS reports;
DROP TABLE IF EXISTS blocks;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS chat_room_messages;
DROP TABLE IF EXISTS chat_rooms;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS user_photos;
DROP TABLE IF EXISTS password_resets;
DROP TABLE IF EXISTS email_verifications;
DROP TABLE IF EXISTS auth_identities;
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS report_status;
DROP TYPE IF EXISTS subscription_status;
DROP TYPE IF EXISTS moderation_status;
DROP TYPE IF EXISTS gender;
