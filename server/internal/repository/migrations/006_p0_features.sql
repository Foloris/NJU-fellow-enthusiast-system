CREATE TABLE IF NOT EXISTS notifications (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 user_id BIGINT NOT NULL,
 category ENUM('system','interaction','recruitment') NOT NULL,
 kind VARCHAR(50) NOT NULL,
 title VARCHAR(120) NOT NULL,
 body VARCHAR(300) NOT NULL,
 link VARCHAR(255) NOT NULL,
 actor_id BIGINT NULL,
 is_read TINYINT(1) NOT NULL DEFAULT 0,
 created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
 INDEX idx_notifications_user_created(user_id, created_at DESC),
 INDEX idx_notifications_user_unread(user_id, is_read),
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
 FOREIGN KEY(actor_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS mate_favorites (
 mate_post_id BIGINT NOT NULL,
 user_id BIGINT NOT NULL,
 created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
 PRIMARY KEY(mate_post_id, user_id),
 FOREIGN KEY(mate_post_id) REFERENCES mate_posts(id) ON DELETE CASCADE,
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

ALTER TABLE mate_posts
 ADD COLUMN event_start_at DATETIME(3) NULL AFTER duration,
 ADD COLUMN event_end_at DATETIME(3) NULL AFTER event_start_at,
 ADD COLUMN cancelled_at DATETIME(3) NULL AFTER closed_at,
 ADD COLUMN cancel_reason VARCHAR(200) NULL AFTER cancelled_at;

ALTER TABLE applications
 MODIFY COLUMN status ENUM('pending','accepted','rejected','left') NOT NULL DEFAULT 'pending';

CREATE TABLE IF NOT EXISTS password_reset_codes (
 email VARCHAR(254) CHARACTER SET ascii COLLATE ascii_general_ci PRIMARY KEY,
 code_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 nonce CHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
 state ENUM('sending','ready','consumed') NOT NULL DEFAULT 'sending',
 expires_at DATETIME(3) NOT NULL,
 next_send_at DATETIME(3) NOT NULL,
 attempts TINYINT UNSIGNED NOT NULL DEFAULT 0,
 INDEX idx_pwd_reset_expiry(expires_at)
) ENGINE=InnoDB;
