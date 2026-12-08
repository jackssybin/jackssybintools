ALTER TABLE pairing_intents ADD COLUMN entry TEXT NOT NULL DEFAULT 'direct';
ALTER TABLE pairing_intents ADD COLUMN channel TEXT NOT NULL DEFAULT '';

ALTER TABLE delivery_grants ADD COLUMN entry TEXT NOT NULL DEFAULT 'direct';
ALTER TABLE delivery_grants ADD COLUMN attribution_channel TEXT NOT NULL DEFAULT '';
