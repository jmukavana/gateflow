import { Form, Head, Link, router } from '@inertiajs/react';
import { RefreshCw, Search, Shield, Trash2, Users } from 'lucide-react';
import { useMemo, useState } from 'react';
import ConfirmDialog from '../../components/ConfirmDialog';
import AppLayout from '../../layouts/AppLayout';

interface APIKey {
    id: number;
    project_id: number;
    name: string;
    prefix: string;
    environment: string;
    revoked_at: string | null;
    allowed_cidrs?: string | null;
    project?: { id: number; name: string };
}

interface Client {
    id: number;
    name: string;
    contact_email: string | null;
}

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';
const inputCls =
    'rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function APIKeysIndex({
    apiKeys = [],
    clients = [],
}: {
    apiKeys?: APIKey[];
    clients?: Client[];
}) {
    const [search, setSearch] = useState('');
    const [statusFilter, setStatusFilter] = useState<'all' | 'active' | 'revoked'>('all');
    const [keyToRevoke, setKeyToRevoke] = useState<APIKey | null>(null);

    const filtered = useMemo(() => {
        return apiKeys.filter((k) => {
            if (statusFilter === 'active' && k.revoked_at) return false;
            if (statusFilter === 'revoked' && !k.revoked_at) return false;
            const q = search.trim().toLowerCase();
            return !q || k.name.toLowerCase().includes(q) || k.prefix.toLowerCase().includes(q);
        });
    }, [apiKeys, search, statusFilter]);

    return (
        <AppLayout>
            <Head title="API Keys — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight">API Keys ({apiKeys.length})</h1>
                        <p className="text-sm text-slate-500 dark:text-slate-400">Audit, rotate, or immediately revoke credentials across all projects.</p>
                    </div>
                    <Link href="/projects" className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500">
                        Issue Key in Project
                    </Link>
                </div>

                <div className="flex flex-wrap gap-3">
                    <div className="relative flex-1 min-w-[220px]">
                        <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
                        <input
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder="Filter by key name or prefix..."
                            className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm text-slate-900 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100"
                        />
                    </div>
                    <select
                        value={statusFilter}
                        onChange={(e) => setStatusFilter(e.target.value as 'all' | 'active' | 'revoked')}
                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-800 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-200"
                    >
                        <option value="all">All Statuses</option>
                        <option value="active">Active Only</option>
                        <option value="revoked">Revoked Only</option>
                    </select>
                </div>

                <div className={`${cardCls} divide-y divide-slate-200 dark:divide-slate-800`}>
                    {filtered.length === 0 ? (
                        <p className="p-6 text-sm text-slate-500 dark:text-slate-400">No API keys match your filter.</p>
                    ) : (
                        filtered.map((k) => (
                            <div key={k.id} className="flex flex-wrap items-center justify-between gap-3 p-4">
                                <div>
                                    <p className="font-medium text-sm">
                                        {k.name}{' '}
                                        <span
                                            className={`ml-1 text-xs ${k.revoked_at
                                                ? 'text-rose-600 dark:text-rose-400'
                                                : 'text-emerald-600 dark:text-emerald-400'
                                                }`}
                                        >
                                            ({k.revoked_at ? 'Revoked' : 'Active'})
                                        </span>
                                    </p>
                                    <p className="text-xs text-slate-500 dark:text-slate-400">
                                        <code>{k.prefix}_••••••••</code>
                                        {k.project && (
                                            <>
                                                {' · '}
                                                <Link href={`/projects/${k.project.id}`} className="text-indigo-600 dark:text-indigo-400 hover:underline">
                                                    {k.project.name}
                                                </Link>
                                            </>
                                        )}
                                    </p>
                                    {k.allowed_cidrs && (
                                        <span className="mt-1 inline-flex items-center gap-1 rounded bg-indigo-50 px-2 py-0.5 text-[11px] font-mono text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300">
                                            <Shield className="h-3 w-3" />
                                            IP Allowlist: {k.allowed_cidrs}
                                        </span>
                                    )}
                                </div>
                                {!k.revoked_at && (
                                    <div className="flex items-center gap-2">
                                        <button
                                            type="button"
                                            onClick={() =>
                                                router.post(`/projects/${k.project_id}/api-keys/${k.id}/rotate`, {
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
                        ))
                    )}
                </div>

                <div className={`${cardCls} p-6 space-y-4`}>
                    <h2 className="text-base font-medium flex items-center gap-2">
                        <Users className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                        API Consumers / Clients ({clients.length})
                    </h2>
                    <Form action="/clients" method="post" className="grid gap-3 sm:grid-cols-3">
                        {({ processing }) => (
                            <>
                                <input name="name" required placeholder="Client Name (e.g. Acme Mobile)" className={inputCls} />
                                <input name="contact_email" type="email" placeholder="contact@client.com" className={inputCls} />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                                >
                                    Add Client
                                </button>
                            </>
                        )}
                    </Form>

                    {clients.length > 0 && (
                        <div className="divide-y divide-slate-200 dark:divide-slate-800/60">
                            {clients.map((c) => (
                                <div key={c.id} className="flex items-center justify-between py-2.5 text-sm">
                                    <div>
                                        <span className="font-medium">{c.name}</span>
                                        {c.contact_email && <span className="ml-2 text-xs text-slate-500 dark:text-slate-400">{c.contact_email}</span>}
                                    </div>
                                    <button
                                        type="button"
                                        onClick={() => router.delete(`/clients/${c.id}`)}
                                        className="rounded p-1 text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400"
                                    >
                                        <Trash2 className="h-4 w-4" />
                                    </button>
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            </div>

            <ConfirmDialog
                open={keyToRevoke !== null}
                title="Revoke API Key"
                message={`Revoke "${keyToRevoke?.name}" (${keyToRevoke?.prefix}) immediately?`}
                confirmLabel="Revoke Key"
                onCancel={() => setKeyToRevoke(null)}
                onConfirm={() => {
                    if (keyToRevoke) {
                        router.delete(`/projects/${keyToRevoke.project_id}/api-keys/${keyToRevoke.id}`);
                    }
                    setKeyToRevoke(null);
                }}
            />
        </AppLayout>
    );
}
