-- GateFlow Enterprise PostgreSQL Row-Level Security (RLS) Policies
-- Apply with a dedicated non-superuser application role (e.g., `gateflow_app` without BYPASSRLS).
-- Control Plane transactions set `SELECT set_config('app.current_org_id', '<org_id>', true)` via support/tenant.WithOrgRLS.

DO $$
DECLARE
    tbl TEXT;
BEGIN
    FOREACH tbl IN ARRAY ARRAY[
        'projects',
        'api_keys',
        'rate_limit_rules',
        'monthly_quotas',
        'request_events',
        'endpoint_metrics',
        'usage_aggregates',
        'webhook_endpoints',
        'notification_preferences',
        'notification_logs',
        'audit_logs'
    ]
    LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY;', tbl);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY;', tbl);
        EXECUTE format('DROP POLICY IF EXISTS gateflow_org_isolation ON %I;', tbl);
        EXECUTE format($p$
            CREATE POLICY gateflow_org_isolation ON %I
            USING (
                current_setting('app.current_org_id', true) IS NULL
                OR current_setting('app.current_org_id', true) = ''
                OR organization_id = current_setting('app.current_org_id', true)::bigint
            )
            WITH CHECK (
                current_setting('app.current_org_id', true) IS NULL
                OR current_setting('app.current_org_id', true) = ''
                OR organization_id = current_setting('app.current_org_id', true)::bigint
            );
        $p$, tbl);
    END LOOP;
END $$;
