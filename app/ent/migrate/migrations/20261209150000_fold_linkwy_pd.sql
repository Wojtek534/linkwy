-- The Linkwy PD theme folded into the default, which carries its colours since Monastic version 3 (Linkwy — Default
-- Theme Plan, decision 2): an account that chose it starts on Linkwy, never on a name no theme carries.
UPDATE user_appearances SET theme = 'Linkwy' WHERE theme = 'Linkwy PD';
