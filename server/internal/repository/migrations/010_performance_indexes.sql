ALTER TABLE mate_posts
 ADD INDEX idx_mate_status_campus_created(status, campus, created_at DESC, id DESC),
 ADD INDEX idx_mate_author_status_created(author_id, status, created_at DESC, id DESC),
 ADD INDEX idx_mate_status_event_start(status, event_start_at, created_at DESC);

ALTER TABLE messages
 ADD INDEX idx_messages_conv_unread(conversation_id, sender_id, read_at);
