-- +goose Up
-- The name sort read "2.jpg" past "20.jpg", as the default collation skips the dot. This collation reads each run of
-- digits as one number, so 2 comes before 10, and 19 before 20.
CREATE COLLATION natural_sort (provider = icu, locale = 'und-u-kn');

DROP INDEX IF EXISTS idx_files_list_by_name;
DROP INDEX IF EXISTS idx_files_list_by_size;
DROP INDEX IF EXISTS idx_files_list_by_type;
CREATE INDEX idx_files_list_by_name ON files(user_id, COALESCE(parent_id, 0), (storage_key IS NULL), (lower(name)) COLLATE natural_sort, id) WHERE trashed_at IS NULL;
CREATE INDEX idx_files_list_by_size ON files(user_id, COALESCE(parent_id, 0), (storage_key IS NULL), size_bytes, (lower(name)) COLLATE natural_sort, id) WHERE trashed_at IS NULL;
CREATE INDEX idx_files_list_by_type ON files(user_id, COALESCE(parent_id, 0), (storage_key IS NULL), content_type, (lower(name)) COLLATE natural_sort, id) WHERE trashed_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_files_list_by_type;
DROP INDEX IF EXISTS idx_files_list_by_size;
DROP INDEX IF EXISTS idx_files_list_by_name;
CREATE INDEX idx_files_list_by_name ON files(user_id, COALESCE(parent_id, 0), (storage_key IS NULL), lower(name), id) WHERE trashed_at IS NULL;
CREATE INDEX idx_files_list_by_size ON files(user_id, COALESCE(parent_id, 0), (storage_key IS NULL), size_bytes, lower(name), id) WHERE trashed_at IS NULL;
CREATE INDEX idx_files_list_by_type ON files(user_id, COALESCE(parent_id, 0), (storage_key IS NULL), content_type, lower(name), id) WHERE trashed_at IS NULL;
DROP COLLATION IF EXISTS natural_sort;
