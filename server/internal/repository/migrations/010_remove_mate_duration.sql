SET @ddl = IF(
 EXISTS (SELECT 1 FROM information_schema.columns
         WHERE table_schema=DATABASE() AND table_name='mate_posts' AND column_name='duration'),
 'ALTER TABLE mate_posts DROP COLUMN duration', 'SELECT 1'
);
PREPARE migration_stmt FROM @ddl;
EXECUTE migration_stmt;
DEALLOCATE PREPARE migration_stmt;
