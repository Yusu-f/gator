-- +goose Up
CREATE TABLE posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    title TEXT,
    url TEXT UNIQUE NOT NULL,
    description TEXT,
    published_at TIMESTAMP,
    feed_id UUID NOT NULL
);

ALTER TABLE posts ADD CONSTRAINT fk_posts_feeds FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE CASCADE;

-- +goose Down
DROP TABLE posts;

