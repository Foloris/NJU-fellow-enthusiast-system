ALTER TABLE mate_posts
 ADD COLUMN is_long_term TINYINT(1) NOT NULL DEFAULT 0 AFTER duration;

UPDATE mate_posts
 SET is_long_term = 1
 WHERE duration LIKE '%长期%'
  OR duration LIKE '%每周%'
  OR duration LIKE '%持续%'
  OR CAST(tags AS CHAR) LIKE '%长期%';

UPDATE mate_posts
 SET campus = '校外'
 WHERE (campus IS NULL OR campus = '仙林')
  AND location LIKE '%紫金山%';
