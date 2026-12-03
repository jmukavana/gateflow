import { Head, usePage } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

interface Endpoint {
    id: number;
    url: string;
    secret_prefix: string;
    is_enabled: boolean;
}

interface Delivery {
    id: number;
    event_type: string;
    status: string;
    attempts: number;
    http_status: number | null;
}

export default function WebhooksIndex({
    endpoints,
    deliveries = [],
}: {
    endpoints: Endpoint[];
    deliveries?: Delivery[];
}) {
    const { flash } = usePage<{ flash?: Record<string, unknown> }>();
    const secret = typeof flash?.created_webhook_secret === 'string' ? flash.created_webhook_secret : null;

    return (
        <AppLayout>
            <Head title="Webhooks — GateFlow" />
            <div className="space-y-6">
                <h1 className="text-2xl font-semibold">Webhooks ({endpoints.length})</h1>

                {secret && (
                    <div className="rounded-xl border border-amber-500/40 bg-amber-500/10 p-4">
                        <p className="text-sm font-medium text-amber-300">Webhook signing secret (shown once):</p>
                        <code className="mt-2 block break-all rounded bg-slate-950 p-2 text-xs text-amber-200">{secret}</code>
                    </div>
                )}

                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                    <h2 className="text-sm font-medium mb-3">Recent Deliveries ({deliveries.length})</h2>
                    {deliveries.length === 0 ? (
                        <p className="text-sm text-slate-400">No webhook deliveries yet.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-400 border-b border-slate-800">
                                <tr>
                                    <th className="py-2">Event</th>
                                    <th className="py-2">Status</th>
                                    <th className="py-2">Attempts</th>
                                    <th className="py-2">HTTP</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-800/60">
                                {deliveries.map((d) => (
                                    <tr key={d.id}>
                                        <td className="py-2 font-mono text-xs">{d.event_type}</td>
                                        <td className="py-2 capitalize">{d.status}</td>
                                        <td className="py-2">{d.attempts}</td>
                                        <td className="py-2">{d.http_status ?? '—'}</td>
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
