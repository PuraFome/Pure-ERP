CREATE TABLE IF NOT EXISTS public.tenant_rls_spike (
  tenant_id UUID NOT NULL,
  marker STRING NOT NULL,
  PRIMARY KEY (tenant_id, marker)
);

ALTER TABLE public.tenant_rls_spike ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.tenant_rls_spike FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_context_isolation ON public.tenant_rls_spike;
CREATE POLICY tenant_context_isolation ON public.tenant_rls_spike
  USING (
    tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID
  )
  WITH CHECK (
    tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID
  );

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.tenant_rls_spike TO runtime;

CREATE TABLE IF NOT EXISTS public.tenant_retry_spike (
  tenant_id UUID NOT NULL PRIMARY KEY,
  value INT8 NOT NULL
);

ALTER TABLE public.tenant_retry_spike ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.tenant_retry_spike FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS tenant_context_isolation ON public.tenant_retry_spike;
CREATE POLICY tenant_context_isolation ON public.tenant_retry_spike
  USING (
    tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID
  )
  WITH CHECK (
    tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID
  );

GRANT SELECT, INSERT, UPDATE ON TABLE public.tenant_retry_spike TO runtime;
