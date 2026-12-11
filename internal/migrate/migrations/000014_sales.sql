CREATE TABLE sales (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  session_id UUID NOT NULL,
  status STRING NOT NULL CHECK (status IN ('completed')),
  fiscal_status STRING NOT NULL CHECK (fiscal_status IN ('not_required', 'pending')),
  currency_code STRING NOT NULL CHECK (length(currency_code) = 3),
  currency_scale INT4 NOT NULL CHECK (currency_scale BETWEEN 0 AND 9),
  total_minor INT8 NOT NULL CHECK (total_minor >= 0),
  idempotency_key UUID NOT NULL,
  request_fingerprint BYTES NOT NULL,
  actor_user_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key),
  FOREIGN KEY (tenant_id, session_id) REFERENCES cash_sessions (tenant_id, id),
  FOREIGN KEY (tenant_id, actor_user_id) REFERENCES tenant_memberships (tenant_id, user_id)
);
CREATE INDEX sales_session_time_idx ON sales (tenant_id, session_id, created_at DESC, id);

CREATE TABLE sale_items (
  tenant_id UUID NOT NULL,
  sale_id UUID NOT NULL,
  product_id UUID NOT NULL,
  sku STRING NOT NULL,
  product_name STRING NOT NULL,
  quantity INT8 NOT NULL CHECK (quantity > 0),
  unit_price DECIMAL NOT NULL CHECK (unit_price >= 0),
  line_total_minor INT8 NOT NULL CHECK (line_total_minor >= 0),
  PRIMARY KEY (tenant_id, sale_id, product_id),
  FOREIGN KEY (tenant_id, sale_id) REFERENCES sales (tenant_id, id),
  FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id)
);

CREATE TABLE sale_payments (
  tenant_id UUID NOT NULL,
  sale_id UUID NOT NULL,
  payment_index INT4 NOT NULL,
  method STRING NOT NULL CHECK (method IN ('cash', 'card', 'pix', 'other')),
  amount_minor INT8 NOT NULL CHECK (amount_minor >= 0),
  PRIMARY KEY (tenant_id, sale_id, payment_index),
  FOREIGN KEY (tenant_id, sale_id) REFERENCES sales (tenant_id, id)
);

ALTER TABLE sales ENABLE ROW LEVEL SECURITY;
ALTER TABLE sales FORCE ROW LEVEL SECURITY;
CREATE POLICY sales_isolation ON sales
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
ALTER TABLE sale_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE sale_items FORCE ROW LEVEL SECURITY;
CREATE POLICY sale_items_isolation ON sale_items
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
ALTER TABLE sale_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE sale_payments FORCE ROW LEVEL SECURITY;
CREATE POLICY sale_payments_isolation ON sale_payments
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT ON TABLE sales, sale_items, sale_payments TO runtime;
GRANT UPDATE ON TABLE cash_sessions TO runtime;
