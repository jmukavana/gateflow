import { Head, Link } from '@inertiajs/react';

interface Project {
    id: number;
    name: string;
    slug: string;
    environment: string;
    upstream_base_url: string;
    status: string;
}

export default function ProjectsShow({ project }: { project: Project }) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title={`${project.name} — GateFlow`} />
            <div className="mx-auto max-w-5xl space-y-6">
                <Link href="/projects" className="text-xs text-indigo-400 hover:underline">
                    &larr; All Projects
                </Link>
                <h1 className="text-2xl font-semibold">{project.name}</h1>
                <p className="text-xs font-mono text-slate-400">
                    /gw/{project.slug} &rarr; {project.upstream_base_url}
                </p>
            </div>
        </div>
    );
}
