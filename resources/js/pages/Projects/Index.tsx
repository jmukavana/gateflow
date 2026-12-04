import { Form, Head, Link } from '@inertiajs/react';
import { FolderKanban, Plus, Search } from 'lucide-react';
import { useMemo, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface Project {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    environment: string;
    upstream_base_url: string;
    status: string;
    timeout_ms: number;
    max_retries: number;
}

const inputCls =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function ProjectsIndex({ projects }: { projects: Project[] }) {
    const [search, setSearch] = useState('');
    const [envFilter, setEnvFilter] = useState('all');
    const [showCreate, setShowCreate] = useState(projects.length === 0);

    const filtered = useMemo(() => {
        return projects.filter((p) => {
            const matchesEnv = envFilter === 'all' || p.environment === envFilter;
            const q = search.trim().toLowerCase();
            const matchesQ =
                !q ||
                p.name.toLowerCase().includes(q) ||
                p.slug.toLowerCase().includes(q) ||
                p.upstream_base_url.toLowerCase().includes(q);
            return matchesEnv && matchesQ;
        });
    }, [projects, search, envFilter]);

    return (
        <AppLayout>
            <Head title="Projects — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <h1 className="text-2xl font-semibold tracking-tight">API Projects</h1>
                        <p className="text-sm text-slate-500 dark:text-slate-400">
                            Register upstream services, configure routes, and issue scoped API keys.
                        </p>
                    </div>
                    <button
                        type="button"
                        onClick={() => setShowCreate((v) => !v)}
                        className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                    >
                        <Plus className="h-4 w-4" />
                        New Project
                    </button>
                </div>

                {showCreate && (
                    <div className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                        <h2 className="text-base font-medium mb-4">Create API Project</h2>
                        <Form action="/projects" method="post" className="grid gap-4 sm:grid-cols-2">
                            {({ errors, processing }) => (
                                <>
                                    <div>
                                        <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Project Name</label>
                                        <input name="name" required placeholder="Payments API" className={inputCls} />
                                        {errors.name && <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>}
                                    </div>
                                    <div>
                                        <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Environment</label>
                                        <select name="environment" defaultValue="development" className={inputCls}>
                                            <option value="development">Development</option>
                                            <option value="staging">Staging</option>
                                            <option value="production">Production</option>
                                        </select>
                                    </div>
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Upstream Base URL</label>
                                        <input
                                            name="upstream_base_url"
                                            type="url"
                                            required
                                            placeholder="https://api.upstream.example.com"
                                            className={inputCls}
                                        />
                                        {errors.upstream_base_url && (
                                            <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.upstream_base_url}</p>
                                        )}
                                    </div>
                                    <div className="sm:col-span-2">
                                        <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Description</label>
                                        <input name="description" placeholder="Optional summary of this API" className={inputCls} />
                                    </div>
                                    <div>
                                        <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Default Timeout (ms)</label>
                                        <input name="timeout_ms" type="number" defaultValue={10000} min={500} className={inputCls} />
                                    </div>
                                    <div>
                                        <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Max Idempotent Retries</label>
                                        <input name="max_retries" type="number" defaultValue={2} min={0} max={3} className={inputCls} />
                                    </div>
                                    <div className="sm:col-span-2 flex justify-end gap-2">
                                        <button
                                            type="button"
                                            onClick={() => setShowCreate(false)}
                                            className="rounded-lg border border-slate-300 px-4 py-2 text-sm text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                        >
                                            Cancel
                                        </button>
                                        <button
                                            type="submit"
                                            disabled={processing}
                                            className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                                        >
                                            {processing ? 'Creating...' : 'Create Project'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    </div>
                )}

                <div className="flex flex-wrap items-center gap-3">
                    <div className="relative flex-1 min-w-[220px]">
                        <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
                        <input
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder="Search projects by name, slug, or upstream URL..."
                            className="w-full rounded-lg border border-slate-300 bg-white pl-9 pr-3 py-2 text-sm text-slate-900 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100"
                        />
                    </div>
                    <select
                        value={envFilter}
                        onChange={(e) => setEnvFilter(e.target.value)}
                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-800 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-200"
                    >
                        <option value="all">All Environments</option>
                        <option value="production">Production</option>
                        <option value="staging">Staging</option>
                        <option value="development">Development</option>
                    </select>
                </div>

                {filtered.length === 0 ? (
                    <div className="rounded-xl border border-dashed border-slate-300 dark:border-slate-800 p-10 text-center text-sm text-slate-500 dark:text-slate-400">
                        No matching projects found.
                    </div>
                ) : (
                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                        {filtered.map((p) => (
                            <Link
                                key={p.id}
                                href={`/projects/${p.id}`}
                                className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs hover:border-indigo-400 dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none dark:hover:border-indigo-500/60 transition flex flex-col justify-between gap-3"
                            >
                                <div>
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="inline-flex items-center gap-2 font-medium truncate">
                                            <FolderKanban className="h-4 w-4 text-indigo-600 dark:text-indigo-400 shrink-0" />
                                            {p.name}
                                        </span>
                                        <span className="rounded bg-slate-100 px-2 py-0.5 text-[11px] uppercase text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                                            {p.environment}
                                        </span>
                                    </div>
                                    {p.description && <p className="mt-1.5 text-xs text-slate-500 dark:text-slate-400 line-clamp-2">{p.description}</p>}
                                </div>
                                <div className="space-y-1 text-xs font-mono text-slate-500 dark:text-slate-400">
                                    <p className="truncate text-indigo-600 dark:text-indigo-300">/api/gw/{p.slug}</p>
                                    <p className="truncate">{p.upstream_base_url}</p>
                                </div>
                            </Link>
                        ))}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
