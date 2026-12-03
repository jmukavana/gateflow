import { Head } from '@inertiajs/react';
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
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

export default function AnalyticsIndex({
    summary,
    statusDistribution,
}: {
    summary: Summary;
    statusDistribution: StatusBucket[];
}) {
    return (
        <AppLayout>
            <Head title="Usage Analytics — GateFlow" />
            <div className="space-y-6">
                <h1 className="text-2xl font-semibold">Usage Analytics</h1>
                <div className="grid gap-4 sm:grid-cols-4">
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-4">
                        <p className="text-xs text-slate-400">Total Requests</p>
                        <p className="mt-1 text-2xl font-semibold">{summary.total_requests}</p>
                    </div>
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-4">
                        <p className="text-xs text-slate-400">p50 Latency</p>
                        <p className="mt-1 text-2xl font-semibold">{Math.round(summary.p50_latency_ms)} ms</p>
                    </div>
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-4">
                        <p className="text-xs text-slate-400">p95 Latency</p>
                        <p className="mt-1 text-2xl font-semibold">{Math.round(summary.p95_latency_ms)} ms</p>
                    </div>
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-4">
                        <p className="text-xs text-slate-400">p99 Latency</p>
                        <p className="mt-1 text-2xl font-semibold">{Math.round(summary.p99_latency_ms)} ms</p>
                    </div>
                </div>

                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                    <h2 className="text-sm font-medium mb-4">HTTP Status Distribution</h2>
                    <div className="h-64">
                        <ResponsiveContainer width="100%" height="100%">
                            <BarChart data={statusDistribution}>
                                <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                                <XAxis dataKey="status_group" stroke="#64748b" fontSize={12} />
                                <YAxis stroke="#64748b" fontSize={12} />
                                <Tooltip />
                                <Bar dataKey="count" fill="#6366f1" radius={[4, 4, 0, 0]} />
                            </BarChart>
                        </ResponsiveContainer>
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
