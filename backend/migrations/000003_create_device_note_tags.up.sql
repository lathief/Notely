CREATE TABLE IF NOT EXISTS device_note_tags (
    device_id   CHAR(36) NOT NULL,
    note_id     CHAR(36) NOT NULL,
    tag         VARCHAR(32) NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    PRIMARY KEY (device_id, note_id, tag),
    INDEX idx_device_note_tags_tag (device_id, tag),
    CONSTRAINT fk_device_note_tags_device_note FOREIGN KEY (device_id, note_id)
        REFERENCES device_notes (device_id, note_id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
