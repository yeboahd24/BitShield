-- fraud_signals table stores available fraud signals
CREATE TABLE IF NOT EXISTS fraud_signals (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    bit_position INT NOT NULL UNIQUE CHECK (bit_position >= 0 AND bit_position < 64),
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- signal_detectors table stores detection rules
CREATE TABLE IF NOT EXISTS signal_detectors (
    id SERIAL PRIMARY KEY,
    signal_id INT NOT NULL REFERENCES fraud_signals(id) ON DELETE CASCADE,
    field_name TEXT NOT NULL,
    operator TEXT NOT NULL CHECK (operator IN ('>', '<', '>=', '<=', '=', '!=', 'contains', 'in')),
    threshold_numeric NUMERIC,
    threshold_text TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Insert default signals
INSERT INTO fraud_signals (name, bit_position, description, enabled) VALUES
('NEW_DEVICE', 0, 'New or unrecognized device', true),
('HIGH_AMOUNT', 1, 'Transaction amount > $1000', true),
('FOREIGN_IP', 2, 'IP from foreign country', true),
('RETRY_COUNT', 3, 'Failed attempts > 3', true),
('ODD_HOUR', 4, 'Transaction between 2-5 AM', true),
('BLACKLISTED', 5, 'Email on blacklist', true),
('VPN_IP', 6, 'VPN detected', true),
('MULTIPLE_CARDS', 7, 'Multiple cards used', true),
('SUSPICIOUS_LOCATION', 8, 'Location risk score > 80', true)
ON CONFLICT (name) DO NOTHING;

-- Insert default detection rules
INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric, enabled)
SELECT id, 'amount', '>', 1000, true FROM fraud_signals WHERE name = 'HIGH_AMOUNT'
ON CONFLICT DO NOTHING;

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text, enabled)
SELECT id, 'device_type', '=', 'new', true FROM fraud_signals WHERE name = 'NEW_DEVICE'
ON CONFLICT DO NOTHING;

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric, enabled)
SELECT id, 'failed_attempts', '>', 3, true FROM fraud_signals WHERE name = 'RETRY_COUNT'
ON CONFLICT DO NOTHING;

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric, enabled)
SELECT id, 'location_risk_score', '>', 80, true FROM fraud_signals WHERE name = 'SUSPICIOUS_LOCATION'
ON CONFLICT DO NOTHING;

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_numeric, enabled)
SELECT id, 'card_count', '>', 1, true FROM fraud_signals WHERE name = 'MULTIPLE_CARDS'
ON CONFLICT DO NOTHING;

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text, enabled)
SELECT id, 'vpn_detected', '=', 'true', true FROM fraud_signals WHERE name = 'VPN_IP'
ON CONFLICT DO NOTHING;

INSERT INTO signal_detectors (signal_id, field_name, operator, threshold_text, enabled)
SELECT id, 'ip_type', '=', 'vpn', true FROM fraud_signals WHERE name = 'VPN_IP'
ON CONFLICT DO NOTHING;

-- fraud_rules table stores all fraud detection rules with bitmask patterns
CREATE TABLE IF NOT EXISTS fraud_rules (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    mask BIGINT NOT NULL,
    severity TEXT NOT NULL DEFAULT 'medium',
    score INT NOT NULL DEFAULT 30,
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

-- Index for fast lookup of enabled rules
CREATE INDEX IF NOT EXISTS idx_fraud_rules_enabled ON fraud_rules(enabled) WHERE enabled = TRUE;

-- Sample rules for testing
INSERT INTO fraud_rules (name, mask, severity, score, description, enabled) VALUES
('High Amount New Device', 3, 'high', 70, 'Transaction over $1000 from new device', true),
('Foreign IP with Retries', 12, 'medium', 30, 'Foreign IP with multiple failed attempts', true),
('Blacklisted User', 32, 'critical', 100, 'User is on blacklist', true),
('VPN with Multiple Cards', 192, 'high', 80, 'VPN detected with multiple card usage', true)
ON CONFLICT (name) DO NOTHING;
