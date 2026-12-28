DO $$ BEGIN RAISE EXCEPTION 'Forward-only migration: repair tag data with a new migration.'; END $$;
