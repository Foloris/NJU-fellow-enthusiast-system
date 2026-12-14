ALTER TABLE messages
 ADD COLUMN msg_type ENUM('text','image','audio') NOT NULL DEFAULT 'text' AFTER content,
 ADD COLUMN media_url VARCHAR(500) NULL AFTER msg_type,
 ADD COLUMN media_duration INT NULL AFTER media_url;
