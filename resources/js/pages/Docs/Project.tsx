import { Head, Link } from '@inertiajs/react';
import { ExternalLink, Lock, Terminal } from 'lucide-react';
import { useState } from 'react';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';

interface Project {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    environment: string;
    timeout_ms: number;
}

interface Route {
    id: number;
    method: string;
    public_path: string;
    upstream_path: string;
    required_scopes: string | null;
}

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';
const codeBoxCls =
    'overflow-x-auto rounded-lg border border-slate-200 bg-slate-950 p-3.5 text-xs font-mono text-slate-100 dark:border-slate-800';

function parseScopes(raw: string | null): string[] {
    if (!raw) return [];
    try {
        const parsed = JSON.parse(raw);
        return Array.isArray(parsed) ? parsed.filter((s): s is string => typeof s === 'string') : [];
    } catch {
        return [];
    }
}

function methodBadge(method: string): string {
    switch (method.toUpperCase()) {
        case 'GET':
            return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300';
        case 'POST':
            return 'bg-indigo-100 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-300';
        case 'PUT':
        case 'PATCH':
            return 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300';
        case 'DELETE':
            return 'bg-rose-100 text-rose-700 dark:bg-rose-500/15 dark:text-rose-300';
        default:
            return 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300';
    }
}

export default function ProjectDocs({
    project,
    routes = [],
    baseUrl,
}: {
    project: Project;
    routes?: Route[];
    baseUrl: string;
}) {
    const [lang, setLang] = useState<'curl' | 'ts' | 'go'>('curl');

    const exampleForRoute = (rt: Route) => {
        const samplePath = rt.public_path.replace(/\{([^}]+)\}/g, 'example_$1');
        const fullUrl = `${baseUrl}${samplePath}`;
        const hasBody = rt.method === 'POST' || rt.method === 'PUT' || rt.method === 'PATCH';

        if (lang === 'ts') {
            return `const res = await fetch("${fullUrl}", {
  method: "${rt.method}",
  headers: {
    "Authorization": \`Bearer \${process.env.GATEFLOW_API_KEY}\`,${hasBody ? '\n    "Content-Type": "application/json",\n    "Idempotency-Key": crypto.randomUUID(),' : ''}
  },${hasBody ? '\n  body: JSON.stringify({ example: true }),' : ''}
});
const data = await res.json();`;
        }
        if (lang === 'go') {
            return `req, _ := http.NewRequestWithContext(ctx, "${rt.method}", "${fullUrl}", ${hasBody ? 'bytes.NewBufferString(`{"example":true}`)' : 'nil'})
req.Header.Set("Authorization", "Bearer "+os.Getenv("GATEFLOW_API_KEY"))${hasBody ? '\nreq.Header.Set("Content-Type", "application/json")' : ''}
resp, err := http.DefaultClient.Do(req)`;
        }
        return `curl -i -X ${rt.method} "${fullUrl}" \\
  -H "Authorization: Bearer gf_live_<prefix>_<secret>"${hasBody ? ' \\\n  -H "Content-Type: application/json" \\\n  -d \'{"example":true}\'' : ''}`;
    };

    return (
        <AppLayout>
            <Head title={`API Docs — ${project.name}`} />
            <div className="mx-auto max-w-6xl space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <div className="flex items-center gap-2 text-xs text-indigo-600 dark:text-indigo-400">
                            <Link href={`/projects/${project.id}`} className="hover:underline">
                                &larr; Back to {project.name}
                            </Link>
                            <span className="text-slate-400">·</span>
                            <Link href="/docs" className="hover:underline">
                                Platform Docs
                            </Link>
                        </div>
                        <h1 className="mt-1 text-2xl font-semibold tracking-tight">{project.name} API Documentation</h1>
                        {project.description && <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">{project.description}</p>}
                    </div>
                    <a
                        href={`/projects/${project.id}/openapi.json`}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                    >
                        <ExternalLink className="h-3.5 w-3.5" />
                        Download OpenAPI 3.0.3 JSON
                    </a>
                </div>

                <div className="grid gap-4 lg:grid-cols-2">
                    <div className={`${cardCls} p-5 space-y-2`}>
                        <p className="text-xs uppercase tracking-wider text-slate-500 dark:text-slate-400">Gateway Base URL</p>
                        <div className="flex items-center justify-between gap-2 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 dark:border-slate-800 dark:bg-slate-950">
                            <code className="truncate text-xs font-mono text-indigo-600 dark:text-indigo-300">{baseUrl}</code>
                            <CopyButton text={baseUrl} />
                        </div>
                        <p className="text-xs text-slate-500 dark:text-slate-400">
                            Environment: <span className="uppercase font-mono">{project.environment}</span> · Timeout: {project.timeout_ms}ms
                        </p>
                    </div>

                    <div className={`${cardCls} p-5 space-y-2`}>
                        <p className="text-xs uppercase tracking-wider text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
                            <Lock className="h-3.5 w-3.5" />
                            Authentication
                        </p>
                        <p className="text-xs text-slate-600 dark:text-slate-300">
                            Authenticate every request with a project API key in either header:
                        </p>
                        <div className="space-y-1 text-xs font-mono text-slate-700 dark:text-slate-300">
                            <p>Authorization: Bearer gf_live_&lt;prefix&gt;_&lt;secret&gt;</p>
                            <p>X-API-Key: gf_live_&lt;prefix&gt;_&lt;secret&gt;</p>
                        </div>
                    </div>
                </div>

                <div className="flex items-center justify-between">
                    <h2 className="text-lg font-semibold flex items-center gap-2">
                        <Terminal className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                        Supported Endpoints ({routes.length})
                    </h2>
                    <div className="flex gap-1.5">
                        {(
                            [
                                ['curl', 'cURL'],
                                ['ts', 'TypeScript'],
                                ['go', 'Go'],
                            ] as const
                        ).map(([id, label]) => (
                            <button
                                key={id}
                                type="button"
                                onClick={() => setLang(id)}
                                className={`rounded-lg px-3 py-1 text-xs font-medium ${
                                    lang === id
                                        ? 'bg-indigo-600 text-white'
                                        : 'border border-slate-300 text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800'
                                }`}
                            >
                                {label}
                            </button>
                        ))}
                    </div>
                </div>

                {routes.length === 0 ? (
                    <div className={`${cardCls} p-8 text-center text-sm text-slate-500 dark:text-slate-400`}>
                        No enabled routes configured yet. Add routes under the{' '}
                        <Link href={`/projects/${project.id}`} className="text-indigo-600 dark:text-indigo-400 hover:underline">
                            Project API Routes tab
                        </Link>
                        .
                    </div>
                ) : (
                    <div className="space-y-4">
                        {routes.map((rt) => {
                            const scopes = parseScopes(rt.required_scopes);
                            const snippet = exampleForRoute(rt);
                            return (
                                <div key={rt.id} className={`${cardCls} p-5 space-y-3`}>
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <div className="flex items-center gap-2.5">
                                            <span className={`rounded px-2 py-0.5 text-xs font-mono font-semibold ${methodBadge(rt.method)}`}>
                                                {rt.method}
                                            </span>
                                            <code className="text-sm font-mono font-medium">{rt.public_path}</code>
                                        </div>
                                        <div className="flex items-center gap-2">
                                            {scopes.length === 0 ? (
                                                <span className="text-xs text-slate-500 dark:text-slate-400">Any active project key</span>
                                            ) : (
                                                scopes.map((s) => (
                                                    <span
                                                        key={s}
                                                        className="rounded bg-slate-100 px-2 py-0.5 text-[11px] font-mono text-slate-700 dark:bg-slate-800 dark:text-slate-300"
                                                    >
                                                        scope: {s}
                                                    </span>
                                                ))
                                            )}
                                            <CopyButton text={snippet} label="Copy" />
                                        </div>
                                    </div>
                                    <pre className={codeBoxCls}>{snippet}</pre>
                                </div>
                            );
                        })}
                    </div>
                )}

                <div className="grid gap-4 lg:grid-cols-2">
                    <div className={`${cardCls} p-5 space-y-2`}>
                        <h3 className="text-sm font-semibold">Rate-Limit &amp; Tracing Response Headers</h3>
                        <ul className="space-y-1 text-xs font-mono text-slate-600 dark:text-slate-300">
                            <li>X-Request-Id: &lt;uuid&gt;</li>
                            <li>X-RateLimit-Limit: 60</li>
                            <li>X-RateLimit-Remaining: 59</li>
                            <li>X-RateLimit-Reset: 1796372400</li>
                            <li>Retry-After: 42 (on HTTP 429)</li>
                        </ul>
                    </div>

                    <div className={`${cardCls} p-5 space-y-2`}>
                        <h3 className="text-sm font-semibold">Standard Error Response</h3>
                        <pre className={codeBoxCls}>{`{
  "error": {
    "code": "rate_limit_exceeded",
    "message": "Rate limit exceeded.",
    "request_id": "3e82bc91-7a28-42d4-91e8-76bd3e972f99"
  }
}`}</pre>
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
