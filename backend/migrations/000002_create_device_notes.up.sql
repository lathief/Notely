CREATE TABLE IF NOT EXISTS device_notes (
    device_id       CHAR(36) NOT NULL,
    note_id         CHAR(36) NOT NULL,
    role            ENUM('EDIT', 'VIEW') NOT NULL,
    last_opened_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (device_id, note_id),
    INDEX idx_device_notes_recent (device_id, last_opened_at),
    CONSTRAINT fk_device_notes_note FOREIGN KEY (note_id) REFERENCES notes (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
