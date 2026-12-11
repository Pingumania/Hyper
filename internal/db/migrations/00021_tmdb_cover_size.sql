-- +goose Up
UPDATE items SET cover = replace(cover, 'https://image.tmdb.org/t/p/original/', 'https://image.tmdb.org/t/p/w500/') WHERE provider = 'tmdb';

-- +goose Down
UPDATE items SET cover = replace(cover, 'https://image.tmdb.org/t/p/w500/', 'https://image.tmdb.org/t/p/original/') WHERE provider = 'tmdb';
