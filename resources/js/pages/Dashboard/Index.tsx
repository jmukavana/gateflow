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
    recentEvents: RecentEvent[];
}

export default function DashboardIndex({ summary, activeKeysCount, timeSeries, topEndpoints, recentEvents }: Props) {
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
            <div className="space-y-6">
                <h1 className="text-2xl font-semibold tracking-tight">Gateway Overview</h1>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
                    {cards.map((c) => (
                        <div key={c.label} className="rounded-xl border border-slate-800 bg-slate-900/70 p-4">
                            <p className="text-xs text-slate-400">{c.label}</p>
                            <p className="mt-1 text-2xl font-semibold">{c.value}</p>
                        </div>
                    ))}
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                        <h2 className="text-sm font-medium mb-4">Requests Over Time</h2>
                        <div className="h-64">
                            <ResponsiveContainer width="100%" height="100%">
                                <AreaChart data={timeSeries}>
                                    <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                                    <XAxis dataKey="bucket" stroke="#64748b" fontSize={11} />
                                    <YAxis stroke="#64748b" fontSize={11} />
                                    <Tooltip />
                                    <Area type="monotone" dataKey="requests" stroke="#6366f1" fill="#6366f1" fillOpacity={0.2} />
                                </AreaChart>
                            </ResponsiveContainer>
                        </div>
                    </div>

                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                        <h2 className="text-sm font-medium mb-4">Top Endpoints</h2>
                        <div className="h-64">
                            <ResponsiveContainer width="100%" height="100%">
                                <BarChart data={topEndpoints}>
                                    <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                                    <XAxis dataKey="matched_route" stroke="#64748b" fontSize={11} />
                                    <YAxis stroke="#64748b" fontSize={11} />
                                    <Tooltip />
                                    <Bar dataKey="total_requests" fill="#10b981" radius={[4, 4, 0, 0]} />
                                </BarChart>
                            </ResponsiveContainer>
                        </div>
                    </div>
                </div>

                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                    <h2 className="text-sm font-medium mb-3">Recent Gateway Activity</h2>
                    {recentEvents.length === 0 ? (
                        <p className="text-sm text-slate-400">No gateway traffic recorded yet.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-400 border-b border-slate-800">
                                <tr>
                                    <th className="py-2">Method</th>
                                    <th className="py-2">Route</th>
                                    <th className="py-2">Status</th>
                                    <th className="py-2">Latency</th>
                                    <th className="py-2">Request ID</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-800/60">
                                {recentEvents.map((ev) => (
                                    <tr key={ev.id}>
                                        <td className="py-2 font-mono text-xs">{ev.method}</td>
                                        <td className="py-2 font-mono text-xs">{ev.matched_route}</td>
                                        <td className="py-2">{ev.status_code}</td>
                                        <td className="py-2">{ev.latency_ms} ms</td>
                                        <td className="py-2 font-mono text-xs text-slate-400">{ev.request_id}</td>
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
