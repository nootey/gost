-- +goose Up
-- The sniffer called HEIC and AVIF application/octet-stream before it read their ftyp box. The bytes are not in reach
-- here, so the extension names the type. The decoders read the bytes, so a wrong extension only means no thumbnail.
UPDATE files SET content_type = 'image/heic'
WHERE content_type = 'application/octet-stream' AND name ~* '\.(heic|heif|hif)$';

UPDATE files SET content_type = 'image/avif'
WHERE content_type = 'application/octet-stream' AND name ~* '\.avif$';

-- +goose Down
UPDATE files SET content_type = 'application/octet-stream' WHERE content_type IN ('image/heic', 'image/avif');
