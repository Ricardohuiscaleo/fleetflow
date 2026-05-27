ALTER TABLE vehicles ADD COLUMN traccar_device_id BIGINT;
CREATE INDEX idx_vehicles_traccar_device ON vehicles(traccar_device_id);
