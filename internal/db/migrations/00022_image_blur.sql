-- +goose Up
-- blur is a tiny blurred JPEG of the image, empty until first needed for an image cached before this column.
ALTER TABLE images ADD COLUMN blur BLOB NOT NULL DEFAULT x'';

-- +goose Down
ALTER TABLE images DROP COLUMN blur;
