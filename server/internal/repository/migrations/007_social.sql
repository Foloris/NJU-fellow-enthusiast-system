CREATE TABLE IF NOT EXISTS user_interests (
 user_id BIGINT PRIMARY KEY,
 tags JSON NOT NULL,
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS user_restrictions (
 user_id BIGINT NOT NULL,
 target_id BIGINT NOT NULL,
 kind ENUM('mute','block') NOT NULL,
 PRIMARY KEY(user_id,target_id),
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
 FOREIGN KEY(target_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS comment_likes (
 comment_id BIGINT NOT NULL,
 user_id BIGINT NOT NULL,
 PRIMARY KEY(comment_id,user_id),
 FOREIGN KEY(comment_id) REFERENCES comments(id) ON DELETE CASCADE,
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;

ALTER TABLE comments ADD COLUMN parent_id BIGINT NULL,
 ADD FOREIGN KEY(parent_id) REFERENCES comments(id) ON DELETE SET NULL;
