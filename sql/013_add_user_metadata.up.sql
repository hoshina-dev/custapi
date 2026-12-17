ALTER TABLE users
ADD COLUMN metadata JSONB NOT NULL DEFAULT '{}'::jsonb
CONSTRAINT users_metadata_is_object CHECK (jsonb_typeof(metadata) = 'object');
