import { Head } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

interface MonthlyQuota {
    id: number;
    api_key_id: number;
    billing_period: string;
    quota_limit: number;
    used_count: number;
    overage_policy: string;
    last_alert_threshold: number;
}

export default function QuotasIndex({ quotas }: { quotas: MonthlyQuota[] }) {
    return (
        <AppLayout>
            <Head title="Quotas — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Monthly Quotas (UTC)</h1>
                    <p className="text-sm text-slate-500 dark:text-slate-400">
                        Real-time quota reservations and threshold alert status per billing period.
                    </p>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                    {quotas.length === 0 ? (
                        <p className="text-sm text-slate-500 dark:text-slate-400">No monthly quota usage recorded yet.</p>
                    ) : (
                        <div className="space-y-4">
                            {quotas.map((q) => {
                                const pct = q.quota_limit > 0 ? Math.min(100, Math.round((q.used_count * 100) / q.quota_limit)) : 0;
                                return (
                                    <div
                                        key={q.id}
                                        className="rounded-lg border border-slate-200 bg-slate-50 p-4 dark:border-slate-800 dark:bg-slate-950/60 space-y-2"
                                    >
                                        <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
                                            <div>
                                                <span className="font-mono font-medium">API Key #{q.api_key_id}</span>
                                                <span className="ml-2 text-xs text-slate-500 dark:text-slate-400">
                                                    Period: {q.billing_period} (UTC)
                                                </span>
                                            </div>
                                            <div className="flex items-center gap-3 text-xs">
                                                <span>
                                                    {q.used_count.toLocaleString()} / {q.quota_limit.toLocaleString()} ({pct}%)
                                                </span>
                                                <span className="rounded bg-slate-200 px-2 py-0.5 capitalize text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                                                    {q.overage_policy}
                                                </span>
                                                <span className="text-amber-700 dark:text-amber-300">Alerted: {q.last_alert_threshold}%</span>
                                            </div>
                                        </div>
                                        <div className="h-2 rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
                                            <div
                                                className={`h-full transition-all ${
                                                    pct >= 90 ? 'bg-rose-500' : pct >= 80 ? 'bg-amber-500' : 'bg-indigo-500'
                                                }`}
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
        </AppLayout>
    );
}
