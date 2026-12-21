ALTER TABLE users
 ADD COLUMN token_version INT NOT NULL DEFAULT 1 AFTER status;

ALTER TABLE messages
 MODIFY COLUMN msg_type ENUM('text','image','audio','share') NOT NULL DEFAULT 'text';

ALTER TABLE conversations
 MODIFY COLUMN application_id BIGINT NULL,
 ADD COLUMN kind ENUM('direct','group') NOT NULL DEFAULT 'direct' AFTER id,
 ADD COLUMN mate_post_id BIGINT NULL UNIQUE AFTER application_id,
 ADD FOREIGN KEY (mate_post_id) REFERENCES mate_posts(id) ON DELETE CASCADE;

CREATE TABLE IF NOT EXISTS conversation_members (
 conversation_id BIGINT NOT NULL,
 user_id BIGINT NOT NULL,
 joined_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
 last_read_at DATETIME(3) NULL,
 PRIMARY KEY(conversation_id, user_id),
 INDEX idx_conv_members_user(user_id),
 FOREIGN KEY(conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;
