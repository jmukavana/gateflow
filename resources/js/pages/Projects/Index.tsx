import { Head, Link } from '@inertiajs/react';

interface Project {
    id: number;
    name: string;
    slug: string;
    environment: string;
    upstream_base_url: string;
    status: string;
}

export default function ProjectsIndex({ projects }: { projects: Project[] }) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title="Projects — GateFlow" />
            <div className="mx-auto max-w-5xl space-y-6">
                <h1 className="text-2xl font-semibold">Projects</h1>
                <div className="grid gap-4 sm:grid-cols-2">
                    {projects.map((p) => (
                        <Link
                            key={p.id}
                            href={`/projects/${p.id}`}
                            className="rounded-xl border border-slate-800 bg-slate-900 p-5 hover:border-indigo-500/60"
                        >
                            <div className="flex items-center justify-between">
                                <h2 className="font-medium">{p.name}</h2>
                                <span className="rounded bg-slate-800 px-2 py-0.5 text-xs uppercase">{p.environment}</span>
                            </div>
                            <p className="mt-1 text-xs font-mono text-slate-400">{p.upstream_base_url}</p>
                        </Link>
                    ))}
                </div>
            </div>
        </div>
    );
}
