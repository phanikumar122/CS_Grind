-- Completion dates are the durable identity; keep every existing record.
ALTER TABLE daily_completions DROP CONSTRAINT daily_completions_date_in_program;

-- A real consecutive-day streak may span many years.
ALTER TABLE streaks
    DROP CONSTRAINT streaks_current_range,
    DROP CONSTRAINT streaks_longest_range,
    DROP CONSTRAINT streaks_total_range,
    DROP CONSTRAINT streaks_last_completed_in_program,
    ADD CONSTRAINT streaks_current_range CHECK (current_streak >= 0),
    ADD CONSTRAINT streaks_longest_range CHECK (longest_streak >= 0),
    ADD CONSTRAINT streaks_total_range CHECK (total_completed_days >= 0);

ALTER TABLE reminder_logs
    DROP CONSTRAINT reminder_logs_date_in_program,
    DROP CONSTRAINT reminder_logs_type_daily;
UPDATE reminder_logs SET reminder_type = 'DAILY' WHERE reminder_type = 'DAILY_2027';
ALTER TABLE reminder_logs
    ALTER COLUMN reminder_type SET DEFAULT 'DAILY',
    ADD CONSTRAINT reminder_logs_type_daily CHECK (reminder_type = 'DAILY');
