-- Refuse to discard history when downgrading to the original single-year app.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM daily_completions WHERE EXTRACT(YEAR FROM schedule_date) <> 2027)
       OR EXISTS (SELECT 1 FROM reminder_logs WHERE EXTRACT(YEAR FROM reminder_date) <> 2027)
       OR EXISTS (SELECT 1 FROM streaks WHERE current_streak > 365 OR longest_streak > 365 OR total_completed_days > 365
                  OR EXTRACT(YEAR FROM last_completed_date) <> 2027) THEN
        RAISE EXCEPTION 'Cannot restore the single-year schema while multi-year history exists';
    END IF;
END $$;

ALTER TABLE daily_completions ADD CONSTRAINT daily_completions_date_in_program
    CHECK (schedule_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31');
ALTER TABLE streaks
    DROP CONSTRAINT streaks_current_range,
    DROP CONSTRAINT streaks_longest_range,
    DROP CONSTRAINT streaks_total_range,
    ADD CONSTRAINT streaks_current_range CHECK (current_streak BETWEEN 0 AND 365),
    ADD CONSTRAINT streaks_longest_range CHECK (longest_streak BETWEEN 0 AND 365),
    ADD CONSTRAINT streaks_total_range CHECK (total_completed_days BETWEEN 0 AND 365),
    ADD CONSTRAINT streaks_last_completed_in_program CHECK (last_completed_date IS NULL OR last_completed_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31');
ALTER TABLE reminder_logs DROP CONSTRAINT reminder_logs_type_daily;
UPDATE reminder_logs SET reminder_type = 'DAILY_2027' WHERE reminder_type = 'DAILY';
ALTER TABLE reminder_logs
    ALTER COLUMN reminder_type SET DEFAULT 'DAILY_2027',
    ADD CONSTRAINT reminder_logs_type_daily CHECK (reminder_type = 'DAILY_2027'),
    ADD CONSTRAINT reminder_logs_date_in_program CHECK (reminder_date BETWEEN DATE '2027-01-01' AND DATE '2027-12-31');
