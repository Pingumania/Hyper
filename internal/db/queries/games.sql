-- name: InsertGameRelease :exec
INSERT INTO releases (item_id, platform, region, date, precision) VALUES (?, ?, ?, ?, ?);

-- Per platform: the Release in the given IGDB region, else worldwide, else the earliest dated, else TBA.

-- name: ListGameReleases :many
SELECT CAST(platform AS TEXT) AS platform, CAST(region AS TEXT) AS region, date, precision FROM (
    SELECT r.platform, r.region, r.date, r.precision,
        ROW_NUMBER() OVER (PARTITION BY r.platform
            ORDER BY r.region IS NOT p.region, r.region IS NOT 'worldwide', r.date IS NULL, r.date) AS n
    FROM releases r
    CROSS JOIN (SELECT CAST(sqlc.arg(region) AS TEXT) AS region) p
    WHERE r.item_id = sqlc.arg(item_id) AND r.platform IS NOT NULL
)
WHERE n = 1
ORDER BY date IS NULL, date, platform;
