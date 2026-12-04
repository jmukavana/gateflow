import { Head, router } from '@inertiajs/react';
import { Filter } from 'lucide-react';
import { useState } from 'react';
import { Area, AreaChart, Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import AppLayout from '../../layouts/AppLayout';

interface Summary {
    total_requests: number;
    success_requests: number;
    failed_requests: number;
    error_rate: number;
    avg_latency_ms: number;
    p50_latency_ms: number;
    p95_latency_ms: number;
    p99_latency_ms: number;
}

interface StatusBucket {
    status_group: string;
    count: number;
}

interface TimePoint {
    bucket: string;
    requests: number;
    errors: number;
}

interface EndpointStat {
    method: string;
    matched_route: string;
    total_requests: number;
    failed_requests: number;
    avg_latency_ms: number;
}

interface ConsumerStat {
    api_key_id: number;
    key_name: string;
    key_prefix: string;
    total_requests: number;
    failed_requests: number;
    avg_latency_ms: number;
}

interface Filters {
    project_id?: number;
    api_key_id?: number;
    environment?: string;
    method?: string;
    date_from?: string;
    date_to?: string;
}

const tooltipStyle = {
    backgroundColor: 'var(--gf-tooltip-bg)',
    borderColor: 'var(--gf-tooltip-border)',
    color: 'var(--gf-tooltip-text)',
    borderRadius: '0.5rem',
};

const inputCls =
    'rounded-lg border border-slate-300 bg-white px-2.5 py-2 text-xs text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function AnalyticsIndex({
    summary,
    statusDistribution = [],
    timeSeries = [],
    topEndpoints = [],
    topConsumers = [],
    projects = [],
    apiKeys = [],
    filters = {},
}: {
    summary: Summary;
    statusDistribution?: StatusBucket[];
    timeSeries?: TimePoint[];
    topEndpoints?: EndpointStat[];
    topConsumers?: ConsumerStat[];
    projects?: { id: number; name: string }[];
    apiKeys?: { id: number; name: string; prefix: string }[];
    filters?: Filters;
}) {
    const [projectId, setProjectId] = useState(filters.project_id ? String(filters.project_id) : '');
    const [apiKeyId, setApiKeyId] = useState(filters.api_key_id ? String(filters.api_key_id) : '');
    const [env, setEnv] = useState(filters.environment ?? '');
    const [method, setMethod] = useState(filters.method ?? '');
    const [dateFrom, setDateFrom] = useState(filters.date_from ?? '');
    const [dateTo, setDateTo] = useState(filters.date_to ?? '');

    const applyFilters = (e: React.FormEvent) => {
        e.preventDefault();
        router.get(
            '/analytics',
            {
                ...(projectId ? { project_id: projectId } : {}),
                ...(apiKeyId ? { api_key_id: apiKeyId } : {}),
                ...(env ? { environment: env } : {}),
                ...(method ? { method } : {}),
                ...(dateFrom ? { date_from: dateFrom } : {}),
                ...(dateTo ? { date_to: dateTo } : {}),
            },
            { preserveState: true },
        );
    };

    return (
        <AppLayout>
            <Head title="Usage Analytics — GateFlow" />
            <div className="mx-auto max-w-7xl space-y-6">
                <h1 className="text-2xl font-semibold tracking-tight">Usage Analytics</h1>

                <form
                    onSubmit={applyFilters}
                    className="rounded-xl border border-slate-200 bg-white p-4 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none grid gap-3 sm:grid-cols-3 lg:grid-cols-7"
                >
                    <select value={projectId} onChange={(e) => setProjectId(e.target.value)} className={inputCls}>
                        <option value="">All Projects</option>
                        {projects.map((p) => (
                            <option key={p.id} value={p.id}>
                                {p.name}
                            </option>
                        ))}
                    </select>
                    <select value={apiKeyId} onChange={(e) => setApiKeyId(e.target.value)} className={inputCls}>
                        <option value="">All API Keys</option>
                        {apiKeys.map((k) => (
                            <option key={k.id} value={k.id}>
                                {k.name}
                            </option>
                        ))}
                    </select>
                    <select value={env} onChange={(e) => setEnv(e.target.value)} className={inputCls}>
                        <option value="">All Environments</option>
                        <option value="production">Production</option>
                        <option value="staging">Staging</option>
                        <option value="development">Development</option>
                    </select>
                    <select value={method} onChange={(e) => setMethod(e.target.value)} className={inputCls}>
                        <option value="">All Methods</option>
                        {['GET', 'POST', 'PUT', 'PATCH', 'DELETE'].map((m) => (
                            <option key={m} value={m}>
                                {m}
                            </option>
                        ))}
                    </select>
                    <input type="date" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} className={inputCls} />
                    <input type="date" value={dateTo} onChange={(e) => setDateTo(e.target.value)} className={inputCls} />
                    <button
                        type="submit"
                        className="inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-3 py-2 text-xs font-medium text-white hover:bg-indigo-500"
                    >
                        <Filter className="h-3.5 w-3.5" />
                        Apply
                    </button>
                </form>

                <div className="grid gap-4 sm:grid-cols-3 lg:grid-cols-6">
                    {[
                        ['Total Requests', summary.total_requests.toLocaleString()],
                        ['Error Rate', `${summary.error_rate.toFixed(2)}%`],
                        ['Avg Latency', `${Math.round(summary.avg_latency_ms)} ms`],
                        ['p50 Latency', `${Math.round(summary.p50_latency_ms)} ms`],
                        ['p95 Latency', `${Math.round(summary.p95_latency_ms)} ms`],
                        ['p99 Latency', `${Math.round(summary.p99_latency_ms)} ms`],
                    ].map(([label, val]) => (
                        <div key={label} className="rounded-xl border border-slate-200 bg-white p-4 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                            <p className="text-xs text-slate-500 dark:text-slate-400">{label}</p>
                            <p className="mt-1 text-xl font-semibold">{val}</p>
                        </div>
                    ))}
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-4">Requests Over Time</h2>
                        <div className="h-64">
                            <ResponsiveContainer width="100%" height="100%">
                                <AreaChart data={timeSeries}>
                                    <CartesianGrid strokeDasharray="3 3" stroke="var(--gf-chart-grid)" />
                                    <XAxis dataKey="bucket" stroke="var(--gf-chart-axis)" fontSize={11} />
                                    <YAxis stroke="var(--gf-chart-axis)" fontSize={11} />
                                    <Tooltip contentStyle={tooltipStyle} />
                                    <Area type="monotone" dataKey="requests" stroke="#6366f1" fill="#6366f1" fillOpacity={0.2} />
                                    <Area type="monotone" dataKey="errors" stroke="#f43f5e" fill="#f43f5e" fillOpacity={0.15} />
                                </AreaChart>
                            </ResponsiveContainer>
                        </div>
                    </div>

                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-4">HTTP Status Distribution</h2>
                        <div className="h-64">
                            <ResponsiveContainer width="100%" height="100%">
                                <BarChart data={statusDistribution}>
                                    <CartesianGrid strokeDasharray="3 3" stroke="var(--gf-chart-grid)" />
                                    <XAxis dataKey="status_group" stroke="var(--gf-chart-axis)" fontSize={12} />
                                    <YAxis stroke="var(--gf-chart-axis)" fontSize={12} />
                                    <Tooltip contentStyle={tooltipStyle} />
                                    <Bar dataKey="count" fill="#6366f1" radius={[4, 4, 0, 0]} />
                                </BarChart>
                            </ResponsiveContainer>
                        </div>
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-3">Top Endpoints</h2>
                        {topEndpoints.length === 0 ? (
                            <p className="text-xs text-slate-500 dark:text-slate-400">No endpoint data for selected filters.</p>
                        ) : (
                            <table className="w-full text-left text-xs">
                                <thead className="text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                    <tr>
                                        <th className="py-2">Endpoint</th>
                                        <th className="py-2">Requests</th>
                                        <th className="py-2">Failed</th>
                                        <th className="py-2">Avg</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                    {topEndpoints.map((ep) => (
                                        <tr key={`${ep.method}:${ep.matched_route}`}>
                                            <td className="py-2 font-mono">
                                                {ep.method} {ep.matched_route}
                                            </td>
                                            <td className="py-2">{ep.total_requests}</td>
                                            <td className="py-2 text-rose-600 dark:text-rose-400">{ep.failed_requests}</td>
                                            <td className="py-2">{Math.round(ep.avg_latency_ms)} ms</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </div>

                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-3">Top API Consumers</h2>
                        {topConsumers.length === 0 ? (
                            <p className="text-xs text-slate-500 dark:text-slate-400">No consumer data for selected filters.</p>
                        ) : (
                            <table className="w-full text-left text-xs">
                                <thead className="text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                    <tr>
                                        <th className="py-2">API Key</th>
                                        <th className="py-2">Requests</th>
                                        <th className="py-2">Failed</th>
                                        <th className="py-2">Avg</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                    {topConsumers.map((c) => (
                                        <tr key={c.api_key_id}>
                                            <td className="py-2">
                                                <span className="font-medium">{c.key_name}</span>{' '}
                                                <code className="text-slate-500 dark:text-slate-400">({c.key_prefix})</code>
                                            </td>
                                            <td className="py-2">{c.total_requests}</td>
                                            <td className="py-2 text-rose-600 dark:text-rose-400">{c.failed_requests}</td>
                                            <td className="py-2">{Math.round(c.avg_latency_ms)} ms</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
