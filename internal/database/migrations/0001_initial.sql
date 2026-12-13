CREATE TABLE results (
    id            INTEGER PRIMARY KEY,
    device_id     TEXT NOT NULL,
    created_at    INTEGER NOT NULL,
    address       TEXT NOT NULL,
    user_agent    TEXT NOT NULL,
    download      REAL NOT NULL,
    upload        REAL NOT NULL,
    ping          REAL NOT NULL,
    jitter        REAL NOT NULL,
    download_ping REAL NOT NULL,
    upload_ping   REAL NOT NULL
) STRICT;

CREATE INDEX results_by_device ON results (device_id, id);

CREATE TABLE sessions (
    token_hash BLOB PRIMARY KEY,
    expires_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;
