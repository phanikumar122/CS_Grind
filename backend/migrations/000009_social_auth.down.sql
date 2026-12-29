-- Refuse to remove sign-in methods from existing users.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM oauth_accounts) OR EXISTS (SELECT 1 FROM users WHERE password_hash IS NULL) THEN
        RAISE EXCEPTION 'Cannot remove social authentication while provider accounts exist';
    END IF;
END $$;
DROP TABLE oauth_flows;
DROP TABLE oauth_accounts;
ALTER TABLE users ALTER COLUMN password_hash SET NOT NULL;
