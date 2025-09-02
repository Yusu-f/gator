-- +goose Up
CREATE TABLE feed_follows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    feed_id UUID NOT NULL,
    user_id UUID NOT NULL
);

ALTER TABLE feed_follows ADD CONSTRAINT fk_feed_follows_feeds FOREIGN KEY (feed_id) REFERENCES feeds(id) ON DELETE CASCADE;
ALTER TABLE feed_follows ADD CONSTRAINT fk_feed_follows_users FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE feed_follows ADD CONSTRAINT unique_feed_user_pair UNIQUE (feed_id, user_id);

-- +goose Down
DROP TABLE feed_follows;