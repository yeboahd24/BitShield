-- Rules queries
-- name: CreateRule :one
INSERT INTO fraud_rules (name, mask, severity, score, description, enabled)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetRuleByID :one
SELECT id, name, mask, severity, score, description, enabled, created_at, updated_at
FROM fraud_rules
WHERE id = $1;

-- name: ListRules :many
SELECT id, name, mask, severity, score, description, enabled, created_at, updated_at
FROM fraud_rules
WHERE ($1::BOOLEAN IS NULL OR enabled = $1)
ORDER BY id DESC
LIMIT $2 OFFSET $3;

-- name: UpdateRule :one
UPDATE fraud_rules
SET name = $2, mask = $3, severity = $4, score = $5, description = $6, enabled = $7, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListEnabledRules :many
SELECT id, name, mask, severity, score, description, enabled, created_at, updated_at
FROM fraud_rules
WHERE enabled = TRUE;

-- Signals queries
-- name: ListEnabledSignals :many
SELECT id, name, bit_position, description
FROM fraud_signals
WHERE enabled = TRUE
ORDER BY bit_position;

-- name: CreateSignal :one
INSERT INTO fraud_signals (name, bit_position, description, enabled)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetSignalByName :one
SELECT id, name, bit_position, description, enabled, created_at
FROM fraud_signals
WHERE name = $1;

-- name: ListAllSignals :many
SELECT id, name, bit_position, description, enabled, created_at
FROM fraud_signals
ORDER BY bit_position;

-- name: ListSignalsWithDetectors :many
SELECT 
    fs.id as signal_id,
    fs.name,
    fs.bit_position,
    fs.description,
    sd.id as detector_id,
    sd.field_name,
    sd.operator,
    sd.threshold_numeric,
    sd.threshold_text
FROM fraud_signals fs
LEFT JOIN signal_detectors sd ON fs.id = sd.signal_id AND sd.enabled = TRUE
WHERE fs.enabled = TRUE
ORDER BY fs.bit_position, sd.id;

-- name: CreateDetector :one
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric, threshold_text, enabled)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListDetectorsBySignal :many
SELECT id, signal_id, field_name, operator, threshold_numeric, threshold_text, enabled, created_at
FROM signal_detectors
WHERE signal_id = $1 AND enabled = TRUE;
