-- +goose Up
CREATE TABLE collections (
    id      INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name    TEXT NOT NULL,
    UNIQUE (user_id, id)
) STRICT;

-- The foreign keys make a Collection hold only its owner's tracked Items, and untracking removes the Item from every Collection.
CREATE TABLE collection_items (
    collection_id INTEGER NOT NULL,
    user_id       INTEGER NOT NULL,
    item_id       INTEGER NOT NULL,
    PRIMARY KEY (collection_id, item_id),
    FOREIGN KEY (user_id, collection_id) REFERENCES collections (user_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, item_id) REFERENCES library_items (user_id, item_id) ON DELETE CASCADE
) STRICT;

CREATE INDEX collection_items_user_item ON collection_items (user_id, item_id);

-- +goose Down
DROP TABLE collection_items;
DROP TABLE collections;
