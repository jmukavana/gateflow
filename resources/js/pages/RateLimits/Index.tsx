import { Head, router, useForm } from '@inertiajs/react';
import { Info, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import ConfirmDialog from '../../components/ConfirmDialog';
import AppLayout from '../../layouts/AppLayout';

interface Rule {
    id: number;
    project_id: number | null;
    api_key_id: number | null;
    environment: string | null;
    algorithm: string;
    max_requests: number;
    window_seconds: number;
    burst_capacity: number | null;
    priority: number;
}

interface Project {
    id: number;
    name: string;
}

interface APIKey {
    id: number;
    name: string;
    prefix: string;
}

export default function RateLimitsIndex({
    rules = [],
    projects = [],
    apiKeys = [],
}: {
    rules?: Rule[];
    projects?: Project[];
    apiKeys?: APIKey[];
}) {
    const [ruleToDelete, setRuleToDelete] = useState<Rule | null>(null);
    const form = useForm({
        algorithm: 'sliding_window',
        max_requests: 60,
        window_seconds: 60,
        burst_capacity: '',
        priority: 10,
        project_id: '',
        api_key_id: '',
        environment: '',
    });

    const submit = (e: React.FormEvent) => {
        e.preventDefault();
        router.post(
            '/rate-limits',
            {
                algorithm: form.data.algorithm,
                max_requests: Number(form.data.max_requests),
                window_seconds: Number(form.data.window_seconds),
                burst_capacity: form.data.burst_capacity ? Number(form.data.burst_capacity) : null,
                priority: Number(form.data.priority),
                project_id: form.data.project_id ? Number(form.data.project_id) : null,
                api_key_id: form.data.api_key_id ? Number(form.data.api_key_id) : null,
                environment: form.data.environment || null,
            },
            { onSuccess: () => form.reset() },
        );
    };

    return (
        <AppLayout>
            <Head title="Rate Limits — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Distributed Rate Limits</h1>
                    <p className="text-sm text-slate-400">Redis-backed atomic limits enforced across organizations, projects, API keys, and environments.</p>
                </div>

                <div className="rounded-xl border border-indigo-500/30 bg-indigo-500/5 p-4 flex items-start gap-3 text-xs text-slate-300">
                    <Info className="h-4 w-4 text-indigo-400 shrink-0 mt-0.5" />
                    <p>
                        <strong>Rule Precedence:</strong> All enabled rules matching an incoming request are evaluated in descending{' '}
                        <code>priority</code> order. If any matching rule rejects the request, the gateway responds immediately with{' '}
                        <code>429 Too Many Requests</code> and <code>Retry-After</code>. If no custom rule matches, the API key or plan RPM default applies.
                    </p>
                </div>

                <form onSubmit={submit} className="rounded-xl border border-slate-800 bg-slate-900/70 p-6 grid gap-4 sm:grid-cols-4">
                    <div>
                        <label className="block text-xs text-slate-400 mb-1">Algorithm</label>
                        <select
                            value={form.data.algorithm}
                            onChange={(e) => form.setData('algorithm', e.target.value)}
                            className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100"
                        >
                            <option value="sliding_window">Sliding Window Counter</option>
                            <option value="fixed_window">Fixed Window</option>
                            <option value="token_bucket">Token Bucket</option>
                        </select>
                    </div>
                    <div>
                        <label className="block text-xs text-slate-400 mb-1">Max Requests</label>
                        <input
                            type="number"
                            min={1}
                            required
                            value={form.data.max_requests}
                            onChange={(e) => form.setData('max_requests', Number(e.target.value))}
                            className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100"
                        />
                    </div>
                    <div>
                        <label className="block text-xs text-slate-400 mb-1">Window (seconds)</label>
                        <input
                            type="number"
                            min={1}
                            required
                            value={form.data.window_seconds}
                            onChange={(e) => form.setData('window_seconds', Number(e.target.value))}
                            className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100"
                        />
                    </div>
                    <div>
                        <label className="block text-xs text-slate-400 mb-1">Priority</label>
                        <input
                            type="number"
                            value={form.data.priority}
                            onChange={(e) => form.setData('priority', Number(e.target.value))}
                            className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100"
                        />
                    </div>
                    <div>
                        <label className="block text-xs text-slate-400 mb-1">Project Scope</label>
                        <select
                            value={form.data.project_id}
                            onChange={(e) => form.setData('project_id', e.target.value)}
                            className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100"
                        >
                            <option value="">All Projects (Org-wide)</option>
                            {projects.map((p) => (
                                <option key={p.id} value={p.id}>
                                    {p.name}
                                </option>
                            ))}
                        </select>
                    </div>
                    <div>
                        <label className="block text-xs text-slate-400 mb-1">API Key Scope</label>
                        <select
                            value={form.data.api_key_id}
                            onChange={(e) => form.setData('api_key_id', e.target.value)}
                            className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100"
                        >
                            <option value="">All API Keys</option>
                            {apiKeys.map((k) => (
                                <option key={k.id} value={k.id}>
                                    {k.name} ({k.prefix})
                                </option>
                            ))}
                        </select>
                    </div>
                    <div>
                        <label className="block text-xs text-slate-400 mb-1">Environment</label>
                        <select
                            value={form.data.environment}
                            onChange={(e) => form.setData('environment', e.target.value)}
                            className="w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100"
                        >
                            <option value="">All Environments</option>
                            <option value="production">Production</option>
                            <option value="staging">Staging</option>
                            <option value="development">Development</option>
                        </select>
                    </div>
                    <div className="flex items-end">
                        <button
                            type="submit"
                            className="w-full inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                        >
                            <Plus className="h-4 w-4" />
                            Add Rule
                        </button>
                    </div>
                </form>

                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                    {rules.length === 0 ? (
                        <p className="text-sm text-slate-400">No custom rate-limit rules configured.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-400 border-b border-slate-800">
                                <tr>
                                    <th className="py-2">Algorithm</th>
                                    <th className="py-2">Limit</th>
                                    <th className="py-2">Scope</th>
                                    <th className="py-2">Priority</th>
                                    <th className="py-2 text-right">Actions</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-800/60">
                                {rules.map((r) => (
                                    <tr key={r.id}>
                                        <td className="py-2.5 font-mono text-xs text-indigo-300">{r.algorithm}</td>
                                        <td className="py-2.5">
                                            {r.max_requests} req / {r.window_seconds}s
                                        </td>
                                        <td className="py-2.5 text-xs text-slate-400">
                                            {r.project_id ? `Project #${r.project_id}` : 'Org-wide'}
                                            {r.api_key_id ? ` · Key #${r.api_key_id}` : ''}
                                            {r.environment ? ` · ${r.environment}` : ''}
                                        </td>
                                        <td className="py-2.5">{r.priority}</td>
                                        <td className="py-2.5 text-right">
                                            <button
                                                type="button"
                                                onClick={() => setRuleToDelete(r)}
                                                className="rounded p-1 text-slate-400 hover:text-rose-400"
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

            <ConfirmDialog
                open={ruleToDelete !== null}
                title="Delete Rate Limit Rule"
                message="Delete this rate limit rule? Traffic will immediately fall back to remaining rules or plan defaults."
                confirmLabel="Delete Rule"
                onCancel={() => setRuleToDelete(null)}
                onConfirm={() => {
                    if (ruleToDelete) {
                        router.delete(`/rate-limits/${ruleToDelete.id}`);
                    }
                    setRuleToDelete(null);
                }}
            />
        </AppLayout>
    );
}
