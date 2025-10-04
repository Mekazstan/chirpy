-- +goose Up
-- +goose StatementBegin
ALTER TABLE users 
ADD COLUMN hashed_password TEXT NOT NULL DEFAULT 'unset';

-- Remove the default after adding the column (optional, keeps 'unset' for existing users)
-- ALTER TABLE users 
-- ALTER COLUMN hashed_password DROP DEFAULT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users 
DROP COLUMN hashed_password;
-- +goose StatementEnd