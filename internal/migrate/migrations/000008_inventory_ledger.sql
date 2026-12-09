CREATE TABLE stock_locations (
  tenant_id UUID NOT NULL REFERENCES tenants (id),
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  code STRING NOT NULL DEFAULT 'MAIN',
  name STRING NOT NULL DEFAULT 'Depósito principal',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id),
  UNIQUE (tenant_id, code)
);

CREATE TABLE stock_balances (
  tenant_id UUID NOT NULL,
  location_id UUID NOT NULL,
  product_id UUID NOT NULL,
  quantity INT8 NOT NULL DEFAULT 0 CHECK (quantity >= 0),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, location_id, product_id),
  FOREIGN KEY (tenant_id, location_id) REFERENCES stock_locations (tenant_id, id),
  FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id)
);

CREATE TABLE stock_movements (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  location_id UUID NOT NULL,
  product_id UUID NOT NULL,
  movement_type STRING NOT NULL CHECK (movement_type IN ('opening_balance', 'manual_receipt', 'adjustment', 'sale', 'return', 'reversal')),
  quantity_delta INT8 NOT NULL CHECK (quantity_delta != 0),
  counted_quantity INT8 NULL CHECK (counted_quantity >= 0),
  reason STRING NOT NULL,
  source_reference STRING NULL,
  idempotency_key UUID NOT NULL,
  actor_user_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key),
  FOREIGN KEY (tenant_id, location_id) REFERENCES stock_locations (tenant_id, id),
  FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  FOREIGN KEY (tenant_id, actor_user_id) REFERENCES tenant_memberships (tenant_id, user_id)
);

CREATE INDEX stock_movements_product_time_idx ON stock_movements (tenant_id, product_id, created_at DESC, id);
CREATE INDEX stock_movements_time_idx ON stock_movements (tenant_id, created_at DESC, id);

ALTER TABLE stock_locations ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_locations FORCE ROW LEVEL SECURITY;
CREATE POLICY stock_locations_isolation ON stock_locations
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

ALTER TABLE stock_balances ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_balances FORCE ROW LEVEL SECURITY;
CREATE POLICY stock_balances_isolation ON stock_balances
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

ALTER TABLE stock_movements ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_movements FORCE ROW LEVEL SECURITY;
CREATE POLICY stock_movements_isolation ON stock_movements
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT, UPDATE ON TABLE stock_locations, stock_balances TO runtime;
GRANT SELECT, INSERT ON TABLE stock_movements TO runtime;
