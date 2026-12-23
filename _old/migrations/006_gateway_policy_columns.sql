ALTER TABLE gateway_events
  ADD COLUMN IF NOT EXISTS policy_action TEXT,
  ADD COLUMN IF NOT EXISTS policy_rule   TEXT,
  ADD COLUMN IF NOT EXISTS policy_reason TEXT;