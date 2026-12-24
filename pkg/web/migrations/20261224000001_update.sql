-- 20261224000001_update.sql
-- +goose Up
INSERT INTO skills (name)
VALUES ('GitOps'),
       ('Observability'),
       ('ELK/OpenSearch'),
       ('VictoriaMetrics · Logs · Traces')
ON CONFLICT(name) DO NOTHING;

-- +goose Down
DELETE
FROM skills
WHERE name IN ('GitOps', 'Observability', 'ELK/OpenSearch', 'VictoriaMetrics · Logs · Traces');
