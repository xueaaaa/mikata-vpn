DROP INDEX plans_one_active_trial;
DROP TABLE trials;
ALTER TABLE plans DROP COLUMN is_trial;
