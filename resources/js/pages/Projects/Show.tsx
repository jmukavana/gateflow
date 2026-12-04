import { Form, Head, Link, router, useForm, usePage } from '@inertiajs/react';
import { BookOpen, ExternalLink, GitBranch, KeyRound, Plus, RefreshCw, Shield, Trash2 } from 'lucide-react';
import { useState } from 'react';
import ConfirmDialog from '../../components/ConfirmDialog';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';

interface Project {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    environment: string;
    upstream_base_url: string;
    status: string;
    timeout_ms: number;
    max_retries: number;
    fail_open_on_redis_error?: boolean;
}

interface ProjectUpstream {
    id: number;
    name: string;
    url: string;
    weight: number;
    is_active: boolean;
    health_check_path: string | null;
}

interface Route {
    id: number;
    method: string;
    public_path: string;
    upstream_path: string;
    required_scopes: string | null;
    is_enabled: boolean;
}

interface APIKey {
    id: number;
    name: string;
    prefix: string;
    environment: string;
    monthly_quota: number | null;
    rate_limit_rpm: number | null;
    revoked_at: string | null;
    expires_at: string | null;
    allowed_cidrs?: string | null;
    scopes?: { scope: string }[];
}

interface Plan {
    id: number;
    name: string;
    requests_per_minute: number;
    monthly_quota: number;
}

interface RateLimitRule {
    id: number;
    algorithm: string;
    max_requests: number;
    window_seconds: number;
    priority: number;
}

interface Summary {
    total_requests: number;
    success_requests: number;
    failed_requests: number;
    error_rate: number;
    p95_latency_ms: number;
}

interface EndpointStat {
    method: string;
    matched_route: string;
    total_requests: number;
    avg_latency_ms: number;
}

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';
const inputCls =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function ProjectsShow({
    project,
    routes = [],
    upstreams = [],
    apiKeys = [],
    plans = [],
    rateLimits = [],
    summary,
    topEndpoints = [],
}: {
    project: Project;
    routes?: Route[];
    upstreams?: ProjectUpstream[];
    apiKeys?: APIKey[];
    plans?: Plan[];
    rateLimits?: RateLimitRule[];
    summary?: Summary;
    topEndpoints?: EndpointStat[];
}) {
    const { flash } = usePage<{ flash?: Record<string, unknown> }>();
    const createdKey = typeof flash?.created_api_key === 'string' ? flash.created_api_key : null;

    const [tab, setTab] = useState<'overview' | 'routes' | 'upstreams' | 'keys' | 'ratelimits' | 'usage' | 'settings'>('overview');
    const [confirmDeleteProject, setConfirmDeleteProject] = useState(false);
    const [keyToRevoke, setKeyToRevoke] = useState<APIKey | null>(null);
    const [routeToDelete, setRouteToDelete] = useState<Route | null>(null);

    const routeForm = useForm({
        method: 'GET',
        public_path: '/payments',
        upstream_path: '/api/payments',
        scopesText: 'payments:read',
    });

    const keyForm = useForm({
        name: '',
        environment: 'live',
        plan_id: plans[0]?.id ? String(plans[0].id) : '',
        monthly_quota: '',
        rate_limit_rpm: '',
        scopesText: 'payments:read',
        cidrsText: '',
    });

    const upstreamForm = useForm({
        name: '',
        url: '',
        weight: '100',
        health_check_path: '/healthz',
    });

    const submitUpstream = (e: React.FormEvent) => {
        e.preventDefault();
        router.post(
            `/projects/${project.id}/upstreams`,
            {
                name: upstreamForm.data.name,
                url: upstreamForm.data.url,
                weight: Number(upstreamForm.data.weight) || 100,
                health_check_path: upstreamForm.data.health_check_path || null,
            },
            { onSuccess: () => upstreamForm.reset('name', 'url') },
        );
    };

    const totalUpstreamWeight = upstreams.reduce((sum, u) => sum + (u.is_active ? Math.max(u.weight, 1) : 0), 0);

    const submitRoute = (e: React.FormEvent) => {
        e.preventDefault();
        const required_scopes = routeForm.data.scopesText
            .split(',')
            .map((s) => s.trim())
            .filter(Boolean);
        router.post(
            `/projects/${project.id}/routes`,
            {
                method: routeForm.data.method,
                public_path: routeForm.data.public_path,
                upstream_path: routeForm.data.upstream_path,
                required_scopes,
                is_enabled: true,
            },
            { onSuccess: () => routeForm.reset() },
        );
    };

    const submitKey = (e: React.FormEvent) => {
        e.preventDefault();
        const scopes = keyForm.data.scopesText
            .split(',')
            .map((s) => s.trim())
            .filter(Boolean);
        const allowed_cidrs = keyForm.data.cidrsText
            .split(',')
            .map((s) => s.trim())
            .filter(Boolean);
        router.post(
            `/projects/${project.id}/api-keys`,
            {
                name: keyForm.data.name,
                environment: keyForm.data.environment,
                plan_id: keyForm.data.plan_id ? Number(keyForm.data.plan_id) : null,
                monthly_quota: keyForm.data.monthly_quota ? Number(keyForm.data.monthly_quota) : null,
                rate_limit_rpm: keyForm.data.rate_limit_rpm ? Number(keyForm.data.rate_limit_rpm) : null,
                scopes,
                allowed_cidrs,
            },
            { onSuccess: () => keyForm.reset('name', 'cidrsText') },
        );
    };

    const gatewayBase = `/api/gw/${project.slug}`;

    return (
        <AppLayout>
            <Head title={`${project.name} — GateFlow`} />
            <div className="mx-auto max-w-6xl space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <Link href="/projects" className="text-xs text-indigo-600 dark:text-indigo-400 hover:underline">
                            &larr; All Projects
                        </Link>
                        <div className="mt-1 flex items-center gap-2.5">
                            <h1 className="text-2xl font-semibold">{project.name}</h1>
                            <span className="rounded bg-slate-200 px-2 py-0.5 text-xs uppercase text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                                {project.environment}
                            </span>
                            <span className="rounded bg-emerald-100 px-2 py-0.5 text-xs capitalize text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300">
                                {project.status}
                            </span>
                        </div>
                        <div className="mt-1 flex flex-wrap items-center gap-2 text-xs font-mono text-slate-500 dark:text-slate-400">
                            <span>
                                {gatewayBase} &rarr; {project.upstream_base_url}
                            </span>
                            <CopyButton text={gatewayBase} label="Copy Base Path" />
                        </div>
                    </div>
                    <div className="flex items-center gap-2">
                        <Link
                            href={`/projects/${project.id}/docs`}
                            className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-indigo-500"
                        >
                            <BookOpen className="h-3.5 w-3.5" />
                            API Docs
                        </Link>
                        <a
                            href={`/projects/${project.id}/openapi.json`}
                            target="_blank"
                            rel="noreferrer"
                            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                        >
                            <ExternalLink className="h-3.5 w-3.5" />
                            OpenAPI 3.0 JSON
                        </a>
                    </div>
                </div>

                {createdKey && (
                    <div className="rounded-xl border border-amber-300 bg-amber-50 p-4 dark:border-amber-500/40 dark:bg-amber-500/10 space-y-2">
                        <div className="flex items-center justify-between gap-3">
                            <p className="text-sm font-medium text-amber-800 dark:text-amber-300">
                                Copy this API key now — the secret will never be shown again:
                            </p>
                            <CopyButton text={createdKey} label="Copy Secret Key" />
                        </div>
                        <code className="block break-all rounded border border-amber-200 bg-white p-2.5 text-xs text-amber-900 dark:border-transparent dark:bg-slate-950 dark:text-amber-200">
                            {createdKey}
                        </code>
                    </div>
                )}

                <div className="flex flex-wrap gap-2 border-b border-slate-200 dark:border-slate-800 pb-2">
                    {(
                        [
                            ['overview', 'Overview'],
                            ['routes', `API Routes (${routes.length})`],
                            ['upstreams', `Upstreams (${upstreams.length})`],
                            ['keys', `API Keys (${apiKeys.length})`],
                            ['ratelimits', `Rate Limits (${rateLimits.length})`],
                            ['usage', 'Usage'],
                            ['settings', 'Settings'],
                        ] as const
                    ).map(([id, label]) => (
                        <button
                            key={id}
                            type="button"
                            onClick={() => setTab(id)}
                            className={`rounded-lg px-3 py-1.5 text-sm font-medium transition ${
                                tab === id
                                    ? 'bg-indigo-600 text-white'
                                    : 'text-slate-600 hover:bg-slate-200/70 dark:text-slate-400 dark:hover:bg-slate-800'
                            }`}
                        >
                            {label}
                        </button>
                    ))}
                </div>

                {tab === 'overview' && (
                    <div className="grid gap-4 sm:grid-cols-4">
                        <div className={`${cardCls} p-4`}>
                            <p className="text-xs text-slate-500 dark:text-slate-400">Total Requests</p>
                            <p className="mt-1 text-2xl font-semibold">{(summary?.total_requests ?? 0).toLocaleString()}</p>
                        </div>
                        <div className={`${cardCls} p-4`}>
                            <p className="text-xs text-slate-500 dark:text-slate-400">Error Rate</p>
                            <p className="mt-1 text-2xl font-semibold">{(summary?.error_rate ?? 0).toFixed(2)}%</p>
                        </div>
                        <div className={`${cardCls} p-4`}>
                            <p className="text-xs text-slate-500 dark:text-slate-400">p95 Latency</p>
                            <p className="mt-1 text-2xl font-semibold">{Math.round(summary?.p95_latency_ms ?? 0)} ms</p>
                        </div>
                        <div className={`${cardCls} p-4`}>
                            <p className="text-xs text-slate-500 dark:text-slate-400">Timeout / Retries</p>
                            <p className="mt-1 text-lg font-semibold">
                                {project.timeout_ms}ms / {project.max_retries}x
                            </p>
                        </div>
                    </div>
                )}

                {tab === 'routes' && (
                    <div className="space-y-6">
                        <form onSubmit={submitRoute} className={`${cardCls} p-5 grid gap-3 sm:grid-cols-5`}>
                            <select value={routeForm.data.method} onChange={(e) => routeForm.setData('method', e.target.value)} className={inputCls}>
                                {['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS'].map((m) => (
                                    <option key={m} value={m}>
                                        {m}
                                    </option>
                                ))}
                            </select>
                            <input
                                value={routeForm.data.public_path}
                                onChange={(e) => routeForm.setData('public_path', e.target.value)}
                                placeholder="/payments/{id}"
                                required
                                className={`${inputCls} font-mono`}
                            />
                            <input
                                value={routeForm.data.upstream_path}
                                onChange={(e) => routeForm.setData('upstream_path', e.target.value)}
                                placeholder="/api/payments/{id}"
                                required
                                className={`${inputCls} font-mono`}
                            />
                            <input
                                value={routeForm.data.scopesText}
                                onChange={(e) => routeForm.setData('scopesText', e.target.value)}
                                placeholder="payments:read, payments:write"
                                className={inputCls}
                            />
                            <button
                                type="submit"
                                className="inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                            >
                                <Plus className="h-4 w-4" />
                                Add Route
                            </button>
                        </form>

                        <div className={`${cardCls} p-5`}>
                            {routes.length === 0 ? (
                                <p className="text-sm text-slate-500 dark:text-slate-400">No routes configured yet.</p>
                            ) : (
                                <table className="w-full text-left text-sm">
                                    <thead className="text-xs uppercase text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                        <tr>
                                            <th className="py-2">Method</th>
                                            <th className="py-2">Public Path</th>
                                            <th className="py-2">Upstream Path</th>
                                            <th className="py-2">Required Scopes</th>
                                            <th className="py-2 text-right">Actions</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                        {routes.map((rt) => (
                                            <tr key={rt.id}>
                                                <td className="py-2.5 font-mono text-xs text-indigo-600 dark:text-indigo-300">{rt.method}</td>
                                                <td className="py-2.5 font-mono text-xs">{rt.public_path}</td>
                                                <td className="py-2.5 font-mono text-xs text-slate-500 dark:text-slate-400">{rt.upstream_path}</td>
                                                <td className="py-2.5 font-mono text-xs text-slate-500 dark:text-slate-400">{rt.required_scopes ?? '—'}</td>
                                                <td className="py-2.5 text-right">
                                                    <button
                                                        type="button"
                                                        onClick={() => setRouteToDelete(rt)}
                                                        className="rounded p-1 text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400"
                                                    >
                                                        <Trash2 className="h-4 w-4" />
                                                    </button>
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            )}
                        </div>
                    </div>
                )}

                {tab === 'upstreams' && (
                    <div className="space-y-6">
                        <div className={`${cardCls} p-5 space-y-4`}>
                            <div>
                                <h2 className="text-sm font-medium flex items-center gap-2">
                                    <GitBranch className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                                    Weighted Upstream Pool &amp; Canary Load Balancing
                                </h2>
                                <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                                    Add multiple upstream backends with relative weights (e.g. 90 primary / 10 canary). GateFlow automatically fails
                                    over when a target&apos;s circuit breaker opens. When empty, traffic uses the default Upstream Base URL.
                                </p>
                            </div>
                            <form onSubmit={submitUpstream} className="grid gap-3 sm:grid-cols-5">
                                <input
                                    value={upstreamForm.data.name}
                                    onChange={(e) => upstreamForm.setData('name', e.target.value)}
                                    placeholder="Target Name (e.g. Primary v1)"
                                    required
                                    className={inputCls}
                                />
                                <input
                                    value={upstreamForm.data.url}
                                    onChange={(e) => upstreamForm.setData('url', e.target.value)}
                                    placeholder="https://api-v2.internal.example.com"
                                    required
                                    className={`${inputCls} sm:col-span-2 font-mono`}
                                />
                                <input
                                    type="number"
                                    min={1}
                                    max={1000}
                                    value={upstreamForm.data.weight}
                                    onChange={(e) => upstreamForm.setData('weight', e.target.value)}
                                    placeholder="Weight (1-1000)"
                                    required
                                    className={inputCls}
                                />
                                <button
                                    type="submit"
                                    className="inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                                >
                                    <Plus className="h-4 w-4" />
                                    Add Target
                                </button>
                            </form>
                        </div>

                        <div className={`${cardCls} p-5`}>
                            {upstreams.length === 0 ? (
                                <p className="text-sm text-slate-500 dark:text-slate-400">
                                    No pool targets configured — 100% of traffic routes to{' '}
                                    <code className="font-mono">{project.upstream_base_url}</code>.
                                </p>
                            ) : (
                                <div className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                    {upstreams.map((u) => {
                                        const pct = totalUpstreamWeight > 0 ? Math.round((Math.max(u.weight, 1) / totalUpstreamWeight) * 100) : 0;
                                        return (
                                            <div key={u.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
                                                <div>
                                                    <p className="font-medium">
                                                        {u.name}{' '}
                                                        <span className="ml-1.5 rounded bg-indigo-50 px-2 py-0.5 text-xs font-mono text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300">
                                                            Weight {u.weight} ({pct}%)
                                                        </span>
                                                    </p>
                                                    <code className="text-xs text-slate-500 dark:text-slate-400">{u.url}</code>
                                                </div>
                                                <button
                                                    type="button"
                                                    onClick={() => router.delete(`/projects/${project.id}/upstreams/${u.id}`)}
                                                    className="rounded p-1.5 text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400"
                                                >
                                                    <Trash2 className="h-4 w-4" />
                                                </button>
                                            </div>
                                        );
                                    })}
                                </div>
                            )}
                        </div>
                    </div>
                )}

                {tab === 'keys' && (
                    <div className="space-y-6">
                        <form onSubmit={submitKey} className={`${cardCls} p-5 grid gap-3 sm:grid-cols-3`}>
                            <input
                                value={keyForm.data.name}
                                onChange={(e) => keyForm.setData('name', e.target.value)}
                                placeholder="Key Name (e.g. Mobile App Client)"
                                required
                                className={inputCls}
                            />
                            <select value={keyForm.data.environment} onChange={(e) => keyForm.setData('environment', e.target.value)} className={inputCls}>
                                <option value="live">Live (gf_live_...)</option>
                                <option value="test">Test (gf_test_...)</option>
                            </select>
                            <select value={keyForm.data.plan_id} onChange={(e) => keyForm.setData('plan_id', e.target.value)} className={inputCls}>
                                <option value="">Custom / Default Plan</option>
                                {plans.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.name} ({p.requests_per_minute} rpm / {p.monthly_quota.toLocaleString()} mo)
                                    </option>
                                ))}
                            </select>
                            <input
                                value={keyForm.data.scopesText}
                                onChange={(e) => keyForm.setData('scopesText', e.target.value)}
                                placeholder="Scopes: payments:read, users:read"
                                className={inputCls}
                            />
                            <input
                                type="number"
                                value={keyForm.data.rate_limit_rpm}
                                onChange={(e) => keyForm.setData('rate_limit_rpm', e.target.value)}
                                placeholder="Override RPM (optional)"
                                className={inputCls}
                            />
                            <input
                                type="number"
                                value={keyForm.data.monthly_quota}
                                onChange={(e) => keyForm.setData('monthly_quota', e.target.value)}
                                placeholder="Override Monthly Quota (optional)"
                                className={inputCls}
                            />
                            <input
                                value={keyForm.data.cidrsText}
                                onChange={(e) => keyForm.setData('cidrsText', e.target.value)}
                                placeholder="Allowed IPs / CIDRs (optional, e.g. 203.0.113.0/24, 10.0.0.5)"
                                className={`${inputCls} sm:col-span-3 font-mono`}
                            />
                            <div className="sm:col-span-3 flex justify-end">
                                <button
                                    type="submit"
                                    className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                                >
                                    <KeyRound className="h-4 w-4" />
                                    Generate API Key
                                </button>
                            </div>
                        </form>

                        <div className={`${cardCls} p-5`}>
                            {apiKeys.length === 0 ? (
                                <p className="text-sm text-slate-500 dark:text-slate-400">No API keys issued yet.</p>
                            ) : (
                                <div className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                    {apiKeys.map((k) => (
                                        <div key={k.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                            <div>
                                                <p className="text-sm font-medium">
                                                    {k.name}{' '}
                                                    <span
                                                        className={`ml-1 text-xs ${
                                                            k.revoked_at
                                                                ? 'text-rose-600 dark:text-rose-400'
                                                                : 'text-emerald-600 dark:text-emerald-400'
                                                        }`}
                                                    >
                                                        ({k.revoked_at ? 'Revoked' : 'Active'})
                                                    </span>
                                                </p>
                                                <code className="text-xs text-slate-500 dark:text-slate-400">{k.prefix}_••••••••</code>
                                                {k.allowed_cidrs && (
                                                    <div className="mt-1 inline-flex items-center gap-1 rounded bg-indigo-50 px-2 py-0.5 text-[11px] font-mono text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300">
                                                        <Shield className="h-3 w-3" />
                                                        CIDRs: {k.allowed_cidrs}
                                                    </div>
                                                )}
                                                {k.scopes && k.scopes.length > 0 && (
                                                    <div className="mt-1 flex flex-wrap gap-1">
                                                        {k.scopes.map((s) => (
                                                            <span
                                                                key={s.scope}
                                                                className="rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-mono text-slate-700 dark:bg-slate-800 dark:text-slate-300"
                                                            >
                                                                {s.scope}
                                                            </span>
                                                        ))}
                                                    </div>
                                                )}
                                            </div>
                                            {!k.revoked_at && (
                                                <div className="flex items-center gap-2">
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            router.post(`/projects/${project.id}/api-keys/${k.id}/rotate`, {
                                                                revoke_old: false,
                                                            })
                                                        }
                                                        className="inline-flex items-center gap-1 rounded-lg border border-slate-300 px-2.5 py-1 text-xs text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
                                                    >
                                                        <RefreshCw className="h-3.5 w-3.5" />
                                                        Rotate
                                                    </button>
                                                    <button
                                                        type="button"
                                                        onClick={() => setKeyToRevoke(k)}
                                                        className="rounded-lg border border-rose-300 px-2.5 py-1 text-xs text-rose-600 hover:bg-rose-50 dark:border-rose-500/40 dark:text-rose-400 dark:hover:bg-rose-500/10"
                                                    >
                                                        Revoke
                                                    </button>
                                                </div>
                                            )}
                                        </div>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>
                )}

                {tab === 'ratelimits' && (
                    <div className="space-y-4">
                        <div className="flex justify-between items-center">
                            <p className="text-sm text-slate-500 dark:text-slate-400">Rules scoped directly to {project.name}.</p>
                            <Link href="/rate-limits" className="text-xs text-indigo-600 dark:text-indigo-400 hover:underline">
                                Manage all organization rate limits &rarr;
                            </Link>
                        </div>
                        <div className={`${cardCls} p-5`}>
                            {rateLimits.length === 0 ? (
                                <p className="text-sm text-slate-500 dark:text-slate-400">
                                    No project-specific rate-limit overrides. Plan/key defaults apply.
                                </p>
                            ) : (
                                <div className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                    {rateLimits.map((rl) => (
                                        <div key={rl.id} className="flex items-center justify-between py-3 text-sm">
                                            <span>
                                                <code className="text-indigo-600 dark:text-indigo-300">{rl.algorithm}</code> — {rl.max_requests} req /{' '}
                                                {rl.window_seconds}s
                                            </span>
                                            <span className="text-xs text-slate-500 dark:text-slate-400">Priority {rl.priority}</span>
                                        </div>
                                    ))}
                                </div>
                            )}
                        </div>
                    </div>
                )}

                {tab === 'usage' && (
                    <div className={`${cardCls} p-5 space-y-4`}>
                        <h2 className="text-sm font-medium">Top Endpoints for {project.name}</h2>
                        {topEndpoints.length === 0 ? (
                            <p className="text-sm text-slate-500 dark:text-slate-400">No gateway traffic recorded for this project yet.</p>
                        ) : (
                            <table className="w-full text-left text-sm">
                                <thead className="text-xs uppercase text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                    <tr>
                                        <th className="py-2">Method</th>
                                        <th className="py-2">Route</th>
                                        <th className="py-2">Requests</th>
                                        <th className="py-2">Avg Latency</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                    {topEndpoints.map((ep) => (
                                        <tr key={`${ep.method}:${ep.matched_route}`}>
                                            <td className="py-2 font-mono text-xs">{ep.method}</td>
                                            <td className="py-2 font-mono text-xs">{ep.matched_route}</td>
                                            <td className="py-2">{ep.total_requests}</td>
                                            <td className="py-2">{Math.round(ep.avg_latency_ms)} ms</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </div>
                )}

                {tab === 'settings' && (
                    <div className="space-y-6">
                        <div className={`${cardCls} p-6`}>
                            <h2 className="text-base font-medium mb-4">Project Configuration</h2>
                            <Form action={`/projects/${project.id}`} method="put" className="grid gap-4 sm:grid-cols-2">
                                {({ processing }) => (
                                    <>
                                        <div>
                                            <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Name</label>
                                            <input name="name" defaultValue={project.name} required className={inputCls} />
                                        </div>
                                        <div>
                                            <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Environment</label>
                                            <select name="environment" defaultValue={project.environment} className={inputCls}>
                                                <option value="development">Development</option>
                                                <option value="staging">Staging</option>
                                                <option value="production">Production</option>
                                            </select>
                                        </div>
                                        <div className="sm:col-span-2">
                                            <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Upstream Base URL</label>
                                            <input name="upstream_base_url" defaultValue={project.upstream_base_url} required className={inputCls} />
                                        </div>
                                        <div>
                                            <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Status</label>
                                            <select name="status" defaultValue={project.status} className={inputCls}>
                                                <option value="active">Active</option>
                                                <option value="disabled">Disabled</option>
                                            </select>
                                        </div>
                                        <div>
                                            <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Timeout (ms)</label>
                                            <input name="timeout_ms" type="number" defaultValue={project.timeout_ms} className={inputCls} />
                                        </div>
                                        <div className="sm:col-span-2">
                                            <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">
                                                Redis Outage Policy (Rate Limit &amp; Quota Failover)
                                            </label>
                                            <select
                                                name="fail_open_on_redis_error"
                                                defaultValue={project.fail_open_on_redis_error ? 'true' : 'false'}
                                                className={inputCls}
                                            >
                                                <option value="false">Fail Closed (Return 503 if Redis is unreachable — Strict Protection)</option>
                                                <option value="true">Fail Open (Allow traffic through if Redis is unreachable — High Availability)</option>
                                            </select>
                                        </div>
                                        <div className="sm:col-span-2 flex justify-end">
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                                            >
                                                Save Project Settings
                                            </button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        </div>

                        <div className="rounded-xl border border-rose-300 bg-rose-50 p-5 dark:border-rose-500/30 dark:bg-rose-500/5 flex items-center justify-between">
                            <div>
                                <h3 className="text-sm font-medium text-rose-700 dark:text-rose-300">Danger Zone</h3>
                                <p className="text-xs text-slate-600 dark:text-slate-400">
                                    Deleting this project revokes all associated keys and routes.
                                </p>
                            </div>
                            <button
                                type="button"
                                onClick={() => setConfirmDeleteProject(true)}
                                className="rounded-lg bg-rose-600 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-rose-500"
                            >
                                Delete Project
                            </button>
                        </div>
                    </div>
                )}
            </div>

            <ConfirmDialog
                open={confirmDeleteProject}
                title="Delete Project"
                message={`Delete "${project.name}"? All routes and API keys in this project will immediately stop working.`}
                confirmLabel="Delete Project"
                onCancel={() => setConfirmDeleteProject(false)}
                onConfirm={() => {
                    setConfirmDeleteProject(false);
                    router.delete(`/projects/${project.id}`);
                }}
            />

            <ConfirmDialog
                open={keyToRevoke !== null}
                title="Revoke API Key"
                message={`Immediately revoke "${keyToRevoke?.name}" (${keyToRevoke?.prefix})? Clients using this key will receive 401 Unauthorized.`}
                confirmLabel="Revoke Key"
                onCancel={() => setKeyToRevoke(null)}
                onConfirm={() => {
                    if (keyToRevoke) {
                        router.delete(`/projects/${project.id}/api-keys/${keyToRevoke.id}`);
                    }
                    setKeyToRevoke(null);
                }}
            />

            <ConfirmDialog
                open={routeToDelete !== null}
                title="Delete Route"
                message={`Remove route ${routeToDelete?.method} ${routeToDelete?.public_path}?`}
                confirmLabel="Delete Route"
                onCancel={() => setRouteToDelete(null)}
                onConfirm={() => {
                    if (routeToDelete) {
                        router.delete(`/projects/${project.id}/routes/${routeToDelete.id}`);
                    }
                    setRouteToDelete(null);
                }}
            />
        </AppLayout>
    );
}
