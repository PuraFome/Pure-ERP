ALTER TABLE sales ADD COLUMN commercial_reversed_at TIMESTAMPTZ NULL;

CREATE INDEX sales_fiscal_commercial_reversal_idx
  ON sales (tenant_id, id)
  WHERE fiscal_status = 'voided' AND commercial_reversed_at IS NULL;
