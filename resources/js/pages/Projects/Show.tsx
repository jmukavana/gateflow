import { Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface Project {
    id: number;
    name: string;
    slug: string;
    environment: string;
    upstream_base_url: string;
    status: string;
}

interface Route {
    id: number;
    method: string;
    public_path: string;
    upstream_path: string;
    is_enabled: boolean;
}

interface APIKey {
    id: number;
    name: string;
    prefix: string;
    environment: string;
    revoked_at: string | null;
}

export default function ProjectsShow({
    project,
    routes = [],
    apiKeys = [],
}: {
    project: Project;
    routes?: Route[];
    apiKeys?: APIKey[];
}) {
    const { flash } = usePage<{ flash?: Record<string, unknown> }>();
    const createdKey = typeof flash?.created_api_key === 'string' ? flash.created_api_key : null;
    const [tab, setTab] = useState<'overview' | 'routes' | 'keys'>('overview');

    return (
        <AppLayout>
            <Head title={`${project.name} — GateFlow`} />
            <div className="space-y-6">
                <div className="flex items-center justify-between">
                    <div>
                        <Link href="/projects" className="text-xs text-indigo-400 hover:underline">
                            &larr; All Projects
                        </Link>
                        <h1 className="mt-1 text-2xl font-semibold">{project.name}</h1>
                        <p className="text-xs font-mono text-slate-400">
                            /api/gw/{project.slug} &rarr; {project.upstream_base_url}
                        </p>
                    </div>
                    <a
                        href={`/projects/${project.id}/openapi.json`}
                        target="_blank"
                        rel="noreferrer"
                        className="rounded-lg border border-slate-700 px-3 py-1.5 text-xs hover:bg-slate-800"
                    >
                        OpenAPI 3.0 Spec
                    </a>
                </div>

                {createdKey && (
                    <div className="rounded-xl border border-amber-500/40 bg-amber-500/10 p-4">
                        <p className="text-sm font-medium text-amber-300">Save this API key now — it will not be shown again:</p>
                        <code className="mt-2 block break-all rounded bg-slate-950 p-2 text-xs text-amber-200">{createdKey}</code>
                    </div>
                )}

                <div className="flex gap-2 border-b border-slate-800 pb-2">
                    {(['overview', 'routes', 'keys'] as const).map((t) => (
                        <button
                            key={t}
                            type="button"
                            onClick={() => setTab(t)}
                            className={`rounded-lg px-3 py-1.5 text-sm capitalize ${
                                tab === t ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:bg-slate-800'
                            }`}
                        >
                            {t}
                        </button>
                    ))}
                </div>

                {tab === 'overview' && (
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5 space-y-2 text-sm">
                        <p>Environment: <span className="uppercase font-mono">{project.environment}</span></p>
                        <p>Status: <span className="capitalize">{project.status}</span></p>
                        <p>Configured Routes: {routes.length}</p>
                        <p>API Keys: {apiKeys.length}</p>
                    </div>
                )}

                {tab === 'routes' && (
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                        {routes.length === 0 ? (
                            <p className="text-sm text-slate-400">No routes configured.</p>
                        ) : (
                            <table className="w-full text-left text-sm">
                                <thead className="text-xs uppercase text-slate-400 border-b border-slate-800">
                                    <tr>
                                        <th className="py-2">Method</th>
                                        <th className="py-2">Public Path</th>
                                        <th className="py-2">Upstream Path</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-slate-800/60">
                                    {routes.map((rt) => (
                                        <tr key={rt.id}>
                                            <td className="py-2 font-mono text-xs">{rt.method}</td>
                                            <td className="py-2 font-mono text-xs">{rt.public_path}</td>
                                            <td className="py-2 font-mono text-xs text-slate-400">{rt.upstream_path}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </div>
                )}

                {tab === 'keys' && (
                    <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                        {apiKeys.length === 0 ? (
                            <p className="text-sm text-slate-400">No API keys issued for this project.</p>
                        ) : (
                            <div className="divide-y divide-slate-800/60">
                                {apiKeys.map((k) => (
                                    <div key={k.id} className="flex items-center justify-between py-3">
                                        <div>
                                            <p className="text-sm font-medium">{k.name}</p>
                                            <code className="text-xs text-slate-400">{k.prefix}_••••••••</code>
                                        </div>
                                        <span className="text-xs text-slate-400">{k.revoked_at ? 'Revoked' : 'Active'}</span>
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
