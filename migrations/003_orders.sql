-- Orders / Deliveries
CREATE TABLE IF NOT EXISTS orders (
  id BIGSERIAL PRIMARY KEY,
  tenant_id BIGINT REFERENCES tenants(id) ON DELETE CASCADE,
  vehicle_id BIGINT REFERENCES vehicles(id) ON DELETE SET NULL,
  driver_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
  tracking_code_id BIGINT REFERENCES tracking_codes(id) ON DELETE SET NULL,
  status VARCHAR(50) NOT NULL DEFAULT 'assigned',
  origin_lat DOUBLE PRECISION,
  origin_lng DOUBLE PRECISION,
  dest_lat DOUBLE PRECISION,
  dest_lng DOUBLE PRECISION,
  origin_address TEXT,
  dest_address TEXT,
  client_name VARCHAR(255),
  client_phone VARCHAR(50),
  notes TEXT,
  pod_signature TEXT,
  pod_photo TEXT,
  delivered_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_tenant ON orders(tenant_id);
CREATE INDEX IF NOT EXISTS idx_orders_vehicle ON orders(vehicle_id);
CREATE INDEX IF NOT EXISTS idx_orders_driver ON orders(driver_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);

-- Driver ↔ Vehicle assignments
CREATE TABLE IF NOT EXISTS driver_vehicles (
  id BIGSERIAL PRIMARY KEY,
  tenant_id BIGINT REFERENCES tenants(id) ON DELETE CASCADE,
  driver_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
  vehicle_id BIGINT REFERENCES vehicles(id) ON DELETE CASCADE,
  assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  ended_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_dv_active ON driver_vehicles(driver_id, vehicle_id) WHERE ended_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_dv_tenant ON driver_vehicles(tenant_id);
CREATE INDEX IF NOT EXISTS idx_dv_driver ON driver_vehicles(driver_id);
CREATE INDEX IF NOT EXISTS idx_dv_vehicle ON driver_vehicles(vehicle_id);
