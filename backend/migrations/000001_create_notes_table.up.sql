CREATE TABLE IF NOT EXISTS notes (
    id              CHAR(36) PRIMARY KEY,
    edit_slug       VARCHAR(32) NOT NULL UNIQUE,
    view_slug       VARCHAR(32) NOT NULL UNIQUE,
    title           VARCHAR(255) NOT NULL DEFAULT 'Untitled Note',
    content         LONGTEXT NOT NULL,
    version         INT UNSIGNED NOT NULL DEFAULT 1,
    password_hash   VARCHAR(255) NULL,
    expires_at      TIMESTAMP NULL DEFAULT NULL,
    last_edited_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    INDEX idx_edit_slug (edit_slug),
    INDEX idx_view_slug (view_slug),
    INDEX idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
