-- +goose Up
CREATE TABLE item_relations (
    item_id    INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    position   INTEGER NOT NULL,
    relation   TEXT NOT NULL,
    related_id INTEGER NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, position)
) STRICT;

CREATE INDEX item_relations_related ON item_relations (related_id);

-- +goose Down
DROP TABLE item_relations;
