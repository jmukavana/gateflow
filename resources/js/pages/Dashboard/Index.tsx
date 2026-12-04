import { Head } from '@inertiajs/react';
import { Area, AreaChart, Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import AppLayout from '../../layouts/AppLayout';

interface Summary {
    total_requests: number;
    success_requests: number;
    failed_requests: number;
    error_rate: number;
    p95_latency_ms: number;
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

interface StatusBucket {
    status_group: string;
    count: number;
}

interface QuotaRow {
    id: number;
    api_key_id: number;
    billing_period: string;
    quota_limit: number;
    used_count: number;
}

interface RecentEvent {
    id: number;
    request_id: string;
    method: string;
    matched_route: string;
    status_code: number;
    latency_ms: number;
    occurred_at: string;
}

interface Props {
    summary: Summary;
    activeKeysCount: number;
    timeSeries: TimePoint[];
    topEndpoints: EndpointStat[];
    topConsumers?: ConsumerStat[];
    statusDistribution?: StatusBucket[];
    quotas?: QuotaRow[];
    recentEvents: RecentEvent[];
}

const tooltipStyle = {
    backgroundColor: 'var(--gf-tooltip-bg)',
    borderColor: 'var(--gf-tooltip-border)',
    color: 'var(--gf-tooltip-text)',
    borderRadius: '0.5rem',
};

export default function DashboardIndex({
    summary,
    activeKeysCount,
    timeSeries,
    topEndpoints,
    topConsumers = [],
    statusDistribution = [],
    quotas = [],
    recentEvents,
}: Props) {
    const cards = [
        { label: 'Total Requests', value: summary.total_requests.toLocaleString() },
        { label: 'Successful', value: summary.success_requests.toLocaleString() },
        { label: 'Error Rate', value: `${summary.error_rate.toFixed(2)}%` },
        { label: 'p95 Latency', value: `${Math.round(summary.p95_latency_ms)} ms` },
        { label: 'Active API Keys', value: activeKeysCount.toLocaleString() },
    ];

    return (
        <AppLayout>
            <Head title="Overview — GateFlow" />
            <div className="mx-auto max-w-7xl space-y-6">
                <h1 className="text-2xl font-semibold tracking-tight">Gateway Overview</h1>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
                    {cards.map((c) => (
                        <div key={c.label} className="rounded-xl border border-slate-200 bg-white p-4 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                            <p className="text-xs text-slate-500 dark:text-slate-400">{c.label}</p>
                            <p className="mt-1 text-2xl font-semibold">{c.value}</p>
                        </div>
                    ))}
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-4">Requests Over Time</h2>
                        <div className="h-60">
                            <ResponsiveContainer width="100%" height="100%">
                                <AreaChart data={timeSeries}>
                                    <CartesianGrid strokeDasharray="3 3" stroke="var(--gf-chart-grid)" />
                                    <XAxis dataKey="bucket" stroke="var(--gf-chart-axis)" fontSize={11} />
                                    <YAxis stroke="var(--gf-chart-axis)" fontSize={11} />
                                    <Tooltip contentStyle={tooltipStyle} />
                                    <Area type="monotone" dataKey="requests" stroke="#6366f1" fill="#6366f1" fillOpacity={0.2} />
                                </AreaChart>
                            </ResponsiveContainer>
                        </div>
                    </div>

                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-4">HTTP Status Distribution</h2>
                        <div className="h-60">
                            <ResponsiveContainer width="100%" height="100%">
                                <BarChart data={statusDistribution}>
                                    <CartesianGrid strokeDasharray="3 3" stroke="var(--gf-chart-grid)" />
                                    <XAxis dataKey="status_group" stroke="var(--gf-chart-axis)" fontSize={11} />
                                    <YAxis stroke="var(--gf-chart-axis)" fontSize={11} />
                                    <Tooltip contentStyle={tooltipStyle} />
                                    <Bar dataKey="count" fill="#10b981" radius={[4, 4, 0, 0]} />
                                </BarChart>
                            </ResponsiveContainer>
                        </div>
                    </div>
                </div>

                <div className="grid gap-6 lg:grid-cols-3">
                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-3">Top Endpoints</h2>
                        {topEndpoints.length === 0 ? (
                            <p className="text-xs text-slate-500 dark:text-slate-400">No endpoint traffic yet.</p>
                        ) : (
                            <div className="space-y-2 text-xs">
                                {topEndpoints.map((ep) => (
                                    <div key={`${ep.method}:${ep.matched_route}`} className="flex items-center justify-between">
                                        <span className="font-mono truncate">
                                            {ep.method} {ep.matched_route}
                                        </span>
                                        <span className="text-slate-500 dark:text-slate-400">{ep.total_requests}</span>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-3">Top API Consumers</h2>
                        {topConsumers.length === 0 ? (
                            <p className="text-xs text-slate-500 dark:text-slate-400">No consumer traffic yet.</p>
                        ) : (
                            <div className="space-y-2 text-xs">
                                {topConsumers.map((c) => (
                                    <div key={c.api_key_id} className="flex items-center justify-between">
                                        <span className="truncate">{c.key_name}</span>
                                        <span className="font-mono text-slate-500 dark:text-slate-400">{c.total_requests} req</span>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-sm font-medium mb-3">Quota Utilization</h2>
                        {quotas.length === 0 ? (
                            <p className="text-xs text-slate-500 dark:text-slate-400">No active monthly quotas yet.</p>
                        ) : (
                            <div className="space-y-3">
                                {quotas.map((q) => {
                                    const pct = q.quota_limit > 0 ? Math.min(100, Math.round((q.used_count * 100) / q.quota_limit)) : 0;
                                    return (
                                        <div key={q.id} className="space-y-1">
                                            <div className="flex justify-between text-xs">
                                                <span className="font-mono">Key #{q.api_key_id}</span>
                                                <span className="text-slate-500 dark:text-slate-400">{pct}%</span>
                                            </div>
                                            <div className="h-1.5 rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
                                                <div
                                                    className={`h-full ${pct >= 90 ? 'bg-rose-500' : pct >= 80 ? 'bg-amber-500' : 'bg-indigo-500'}`}
                                                    style={{ width: `${pct}%` }}
                                                />
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                    </div>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none overflow-x-auto">
                    <h2 className="text-sm font-medium mb-3">Recent Gateway Activity</h2>
                    {recentEvents.length === 0 ? (
                        <p className="text-sm text-slate-500 dark:text-slate-400">No gateway traffic recorded yet.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                <tr>
                                    <th className="py-2">Method</th>
                                    <th className="py-2">Route</th>
                                    <th className="py-2">Status</th>
                                    <th className="py-2">Latency</th>
                                    <th className="py-2">Request ID</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                {recentEvents.map((ev) => (
                                    <tr key={ev.id}>
                                        <td className="py-2 font-mono text-xs">{ev.method}</td>
                                        <td className="py-2 font-mono text-xs">{ev.matched_route}</td>
                                        <td className="py-2">{ev.status_code}</td>
                                        <td className="py-2">{ev.latency_ms} ms</td>
                                        <td className="py-2 font-mono text-xs text-slate-500 dark:text-slate-400">{ev.request_id}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}
