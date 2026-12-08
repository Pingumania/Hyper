-- +goose Up
ALTER TABLE items ADD COLUMN popularity REAL NOT NULL DEFAULT 0;

-- One row per stored name; rowid is the Item ID for the original name and minus the item_texts rowid for a Language's name, so triggers update rows by key.
CREATE VIRTUAL TABLE item_search USING fts5 (item_id UNINDEXED, name, tokenize = 'unicode61 remove_diacritics 2');

INSERT INTO item_search (rowid, item_id, name) SELECT id, id, original_name FROM items;
INSERT INTO item_search (rowid, item_id, name) SELECT -rowid, item_id, name FROM item_texts;

-- +goose StatementBegin
CREATE TRIGGER item_search_items_insert AFTER INSERT ON items BEGIN
    INSERT INTO item_search (rowid, item_id, name) VALUES (new.id, new.id, new.original_name);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER item_search_items_update AFTER UPDATE OF original_name ON items BEGIN
    UPDATE item_search SET name = new.original_name WHERE rowid = new.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER item_search_items_delete AFTER DELETE ON items BEGIN
    DELETE FROM item_search WHERE rowid = old.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER item_search_texts_insert AFTER INSERT ON item_texts BEGIN
    INSERT INTO item_search (rowid, item_id, name) VALUES (-new.rowid, new.item_id, new.name);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER item_search_texts_update AFTER UPDATE OF name ON item_texts BEGIN
    UPDATE item_search SET name = new.name WHERE rowid = -new.rowid;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER item_search_texts_delete AFTER DELETE ON item_texts BEGIN
    DELETE FROM item_search WHERE rowid = -old.rowid;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER item_search_texts_delete;
DROP TRIGGER item_search_texts_update;
DROP TRIGGER item_search_texts_insert;
DROP TRIGGER item_search_items_delete;
DROP TRIGGER item_search_items_update;
DROP TRIGGER item_search_items_insert;
DROP TABLE item_search;
ALTER TABLE items DROP COLUMN popularity;
