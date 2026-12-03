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
            <div className="space-y-6">
                <h1 className="text-2xl font-semibold">Monthly Quotas (UTC)</h1>
                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                    {quotas.length === 0 ? (
                        <p className="text-sm text-slate-400">No monthly quota usage recorded yet.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-400 border-b border-slate-800">
                                <tr>
                                    <th className="py-2">API Key ID</th>
                                    <th className="py-2">Period (UTC)</th>
                                    <th className="py-2">Consumption</th>
                                    <th className="py-2">Overage Policy</th>
                                    <th className="py-2">Alert Threshold</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-800/60">
                                {quotas.map((q) => {
                                    const pct = q.quota_limit > 0 ? Math.min(100, Math.round((q.used_count * 100) / q.quota_limit)) : 0;
                                    return (
                                        <tr key={q.id}>
                                            <td className="py-2 font-mono">#{q.api_key_id}</td>
                                            <td className="py-2">{q.billing_period}</td>
                                            <td className="py-2">
                                                {q.used_count.toLocaleString()} / {q.quota_limit.toLocaleString()} ({pct}%)
                                            </td>
                                            <td className="py-2 capitalize">{q.overage_policy}</td>
                                            <td className="py-2">{q.last_alert_threshold}%</td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}
