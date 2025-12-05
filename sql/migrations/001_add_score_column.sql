-- Migration: Add score column to fraud_rules table
-- This allows dynamic scoring instead of hardcoded severity mapping

-- Add score column with default value of 30 (medium severity equivalent)
ALTER TABLE fraud_rules ADD COLUMN IF NOT EXISTS score INT NOT NULL DEFAULT 30;

-- Update existing rules with appropriate scores based on current severity
UPDATE fraud_rules SET score = CASE 
    WHEN severity = 'critical' THEN 100
    WHEN severity = 'high' THEN 70
    WHEN severity = 'medium' THEN 30
    WHEN severity = 'low' THEN 10
    ELSE 30
END WHERE score = 30; -- Only update rows that still have default value

-- Add check constraint to ensure score is non-negative
ALTER TABLE fraud_rules ADD CONSTRAINT check_score_non_negative CHECK (score >= 0);