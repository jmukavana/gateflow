import { Head, router, useForm, usePage } from '@inertiajs/react';
import { Plus, RefreshCw, RotateCcw, Trash2 } from 'lucide-react';
import { useState } from 'react';
import ConfirmDialog from '../../components/ConfirmDialog';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';

interface Endpoint {
    id: number;
    url: string;
    description: string | null;
    secret_prefix: string;
    is_enabled: boolean;
}

interface Delivery {
    id: number;
    webhook_endpoint_id: number;
    event_type: string;
    status: string;
    attempts: number;
    http_status: number | null;
    error_message: string | null;
}

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';
const inputCls =
    'rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function WebhooksIndex({
    endpoints = [],
    deliveries = [],
    projects = [],
}: {
    endpoints?: Endpoint[];
    deliveries?: Delivery[];
    projects?: { id: number; name: string }[];
}) {
    const { flash } = usePage<{ flash?: Record<string, unknown> }>();
    const secret = typeof flash?.created_webhook_secret === 'string' ? flash.created_webhook_secret : null;
    const [endpointToDelete, setEndpointToDelete] = useState<Endpoint | null>(null);

    const form = useForm({
        url: '',
        description: '',
        project_id: '',
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        router.post(
            '/webhooks',
            {
                url: form.data.url,
                description: form.data.description || null,
                project_id: form.data.project_id ? Number(form.data.project_id) : null,
                events: ['quota.threshold_reached'],
            },
            { onSuccess: () => form.reset() },
        );
    };

    return (
        <AppLayout>
            <Head title="Webhooks — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Outbound Webhooks ({endpoints.length})</h1>
                    <p className="text-sm text-slate-500 dark:text-slate-400">
                        HMAC-SHA256 signed event notifications with replay protection and automatic retries.
                    </p>
                </div>

                {secret && (
                    <div className="rounded-xl border border-amber-300 bg-amber-50 p-4 dark:border-amber-500/40 dark:bg-amber-500/10 space-y-2">
                        <div className="flex items-center justify-between gap-3">
                            <p className="text-sm font-medium text-amber-800 dark:text-amber-300">Webhook signing secret (shown once — save now):</p>
                            <CopyButton text={secret} label="Copy Secret" />
                        </div>
                        <code className="block break-all rounded border border-amber-200 bg-white p-2 text-xs text-amber-900 dark:border-transparent dark:bg-slate-950 dark:text-amber-200">
                            {secret}
                        </code>
                    </div>
                )}

                <form onSubmit={submit} className={`${cardCls} p-6 grid gap-3 sm:grid-cols-4`}>
                    <input
                        type="url"
                        required
                        value={form.data.url}
                        onChange={(e) => form.setData('url', e.target.value)}
                        placeholder="https://hooks.example.com/gateflow"
                        className={`sm:col-span-2 ${inputCls}`}
                    />
                    <select value={form.data.project_id} onChange={(e) => form.setData('project_id', e.target.value)} className={inputCls}>
                        <option value="">All Projects (Org-wide)</option>
                        {projects.map((p) => (
                            <option key={p.id} value={p.id}>
                                {p.name}
                            </option>
                        ))}
                    </select>
                    <button
                        type="submit"
                        className="inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                    >
                        <Plus className="h-4 w-4" />
                        Add Endpoint
                    </button>
                </form>

                <div className={`${cardCls} p-5`}>
                    <h2 className="text-sm font-medium mb-3">Registered Endpoints</h2>
                    {endpoints.length === 0 ? (
                        <p className="text-sm text-slate-500 dark:text-slate-400">No webhook endpoints registered.</p>
                    ) : (
                        <div className="divide-y divide-slate-200 dark:divide-slate-800/60">
                            {endpoints.map((ep) => (
                                <div key={ep.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                    <div>
                                        <p className="font-mono text-sm">{ep.url}</p>
                                        <p className="text-xs text-slate-500 dark:text-slate-400">Secret prefix: {ep.secret_prefix}••••</p>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <button
                                            type="button"
                                            onClick={() => router.post(`/webhooks/${ep.id}/rotate`)}
                                            className="inline-flex items-center gap-1 rounded-lg border border-slate-300 px-2.5 py-1 text-xs text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
                                        >
                                            <RefreshCw className="h-3.5 w-3.5" />
                                            Rotate Secret
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => setEndpointToDelete(ep)}
                                            className="rounded p-1.5 text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400"
                                        >
                                            <Trash2 className="h-4 w-4" />
                                        </button>
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>

                <div className={`${cardCls} p-5 overflow-x-auto`}>
                    <h2 className="text-sm font-medium mb-3">Recent Deliveries ({deliveries.length})</h2>
                    {deliveries.length === 0 ? (
                        <p className="text-sm text-slate-500 dark:text-slate-400">No webhook deliveries yet.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                <tr>
                                    <th className="py-2">Event</th>
                                    <th className="py-2">Status</th>
                                    <th className="py-2">Attempts</th>
                                    <th className="py-2">HTTP</th>
                                    <th className="py-2 text-right">Action</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                {deliveries.map((d) => (
                                    <tr key={d.id}>
                                        <td className="py-2 font-mono text-xs">{d.event_type}</td>
                                        <td className="py-2 capitalize">{d.status}</td>
                                        <td className="py-2">{d.attempts}</td>
                                        <td className="py-2">{d.http_status ?? '—'}</td>
                                        <td className="py-2 text-right">
                                            <button
                                                type="button"
                                                onClick={() => router.post(`/webhook-deliveries/${d.id}/retry`)}
                                                className="inline-flex items-center gap-1 rounded border border-slate-300 px-2 py-1 text-xs text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"
                                            >
                                                <RotateCcw className="h-3 w-3" />
                                                Retry
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>
            </div>

            <ConfirmDialog
                open={endpointToDelete !== null}
                title="Delete Webhook Endpoint"
                message={`Remove webhook endpoint ${endpointToDelete?.url}?`}
                confirmLabel="Delete"
                onCancel={() => setEndpointToDelete(null)}
                onConfirm={() => {
                    if (endpointToDelete) {
                        router.delete(`/webhooks/${endpointToDelete.id}`);
                    }
                    setEndpointToDelete(null);
                }}
            />
        </AppLayout>
    );
}
