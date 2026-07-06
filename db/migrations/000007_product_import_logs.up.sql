CREATE TABLE product_import_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  user_id uuid REFERENCES users(id),
  file_name text NOT NULL,
  status text NOT NULL DEFAULT 'completed',
  success_count integer NOT NULL DEFAULT 0,
  failed_count integer NOT NULL DEFAULT 0,
  created_count integer NOT NULL DEFAULT 0,
  updated_count integer NOT NULL DEFAULT 0,
  error_summary jsonb NOT NULL DEFAULT '[]'::jsonb,
  started_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT product_import_logs_status_check CHECK (status IN ('processing', 'completed', 'partial_success', 'failed'))
);

CREATE INDEX idx_product_import_logs_tenant_time
  ON product_import_logs (tenant_id, created_at DESC);
