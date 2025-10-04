-- +goose Up
-- +goose StatementBegin

-- Insert sample users
INSERT INTO users (id, email, created_at, updated_at) VALUES
('11111111-1111-1111-1111-111111111111', 'alice@example.com', NOW(), NOW()),
('22222222-2222-2222-2222-222222222222', 'bob@example.com', NOW(), NOW()),
('33333333-3333-3333-3333-333333333333', 'charlie@example.com', NOW(), NOW())
ON CONFLICT (email) DO NOTHING;

-- Insert sample chirps
INSERT INTO chirps (body, user_id, created_at, updated_at) VALUES
('Hello world! This is my first chirp!', '11111111-1111-1111-1111-111111111111', NOW(), NOW()),
('Just enjoying the beautiful weather today ☀️', '11111111-1111-1111-1111-111111111111', NOW() - INTERVAL '1 hour', NOW() - INTERVAL '1 hour'),
('What a kerfuffle at the office today!', '22222222-2222-2222-2222-222222222222', NOW() - INTERVAL '2 hours', NOW() - INTERVAL '2 hours'),
('Learning Go and building Chirpy! So much fun!', '22222222-2222-2222-2222-222222222222', NOW() - INTERVAL '3 hours', NOW() - INTERVAL '3 hours'),
('Anyone want to grab lunch later?', '33333333-3333-3333-3333-333333333333', NOW() - INTERVAL '30 minutes', NOW() - INTERVAL '30 minutes'),
('Just finished reading a great book about distributed systems', '33333333-3333-3333-3333-333333333333', NOW() - INTERVAL '4 hours', NOW() - INTERVAL '4 hours'),
('This sharbert ice cream is amazing!', '11111111-1111-1111-1111-111111111111', NOW() - INTERVAL '15 minutes', NOW() - INTERVAL '15 minutes'),
('Working on some new features for our app. Stay tuned!', '22222222-2222-2222-2222-222222222222', NOW() - INTERVAL '10 minutes', NOW() - INTERVAL '10 minutes'),
('The fornax constellation is visible tonight!', '33333333-3333-3333-3333-333333333333', NOW() - INTERVAL '5 minutes', NOW() - INTERVAL '5 minutes'),
('Another day, another opportunity to learn something new!', '11111111-1111-1111-1111-111111111111', NOW(), NOW())
ON CONFLICT DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove all seed data
DELETE FROM chirps;
DELETE FROM users;
-- +goose StatementEnd