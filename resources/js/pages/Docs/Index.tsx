import { Head, Link } from '@inertiajs/react';
import { BookOpen, Code2, ExternalLink, KeyRound, ShieldCheck, Webhook } from 'lucide-react';
import { useState } from 'react';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';

interface Project {
    id: number;
    name: string;
    slug: string;
    environment: string;
}

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';
const codeBoxCls =
    'overflow-x-auto rounded-lg border border-slate-200 bg-slate-950 p-4 text-xs font-mono text-slate-100 dark:border-slate-800';

export default function DocsIndex({
    projects = [],
    appUrl,
}: {
    projects?: Project[];
    appUrl: string;
}) {
    const [selectedSlug, setSelectedSlug] = useState(projects[0]?.slug ?? 'your-project-slug');
    const [lang, setLang] = useState<'curl' | 'ts' | 'go' | 'python'>('curl');

    const gatewayBase = `${appUrl}/api/gw/${selectedSlug}`;

    const snippets: Record<'curl' | 'ts' | 'go' | 'python', string> = {
        curl: `curl -i "${gatewayBase}/status" \\
  -H "Authorization: Bearer gf_live_<prefix>_<secret>" \\
  -H "X-Request-Id: req_12345"`,
        ts: `const res = await fetch("${gatewayBase}/status", {
  method: "GET",
  headers: {
    "Authorization": \`Bearer \${process.env.GATEFLOW_API_KEY}\`,
    "X-Request-Id": crypto.randomUUID(),
  },
});

if (res.status === 429) {
  const retryAfter = Number(res.headers.get("Retry-After") ?? "1");
  const err = await res.json();
  throw new Error(\`Throttled (\${err.error.code}): retry after \${retryAfter}s\`);
}

const data = await res.json();`,
        go: `req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "${gatewayBase}/status", nil)
req.Header.Set("Authorization", "Bearer "+os.Getenv("GATEFLOW_API_KEY"))

resp, err := http.DefaultClient.Do(req)
if err != nil {
    return err
}
defer resp.Body.Close()
// Inspect resp.Header.Get("X-RateLimit-Remaining") and resp.Header.Get("X-Request-Id")`,
        python: `import os, requests

resp = requests.get(
    "${gatewayBase}/status",
    headers={"X-API-Key": os.environ["GATEFLOW_API_KEY"]},
    timeout=10,
)
resp.raise_for_status()
data = resp.json()`,
    };

    const webhookSnippet = `import crypto from 'node:crypto';

// Header format: X-GateFlow-Signature: t=1700000000,v1=<hex>
export function verifyGateFlowWebhook(secret: string, header: string, rawBody: string): boolean {
  const parts = Object.fromEntries(header.split(',').map((p) => p.trim().split('=')));
  const timestamp = Number(parts.t);
  if (!timestamp || Math.abs(Date.now() / 1000 - timestamp) > 300) return false;

  const expected = crypto
    .createHmac('sha256', secret)
    .update(\`\${parts.t}.\${rawBody}\`)
    .digest('hex');

  return crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(parts.v1 ?? ''));
}`;

    return (
        <AppLayout>
            <Head title="Documentation — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight flex items-center gap-2">
                        <BookOpen className="h-6 w-6 text-indigo-600 dark:text-indigo-400" />
                        GateFlow Documentation
                    </h1>
                    <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
                        Everything you need to expose APIs through GateFlow, integrate consumer applications, and verify signed webhooks.
                    </p>
                </div>

                {projects.length > 0 && (
                    <div className={`${cardCls} p-5 space-y-3`}>
                        <h2 className="text-sm font-semibold">Project-Specific API Reference</h2>
                        <p className="text-xs text-slate-500 dark:text-slate-400">
                            Open interactive endpoint documentation or download OpenAPI 3.0.3 specs for any project in your active workspace:
                        </p>
                        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                            {projects.map((p) => (
                                <div
                                    key={p.id}
                                    className="rounded-lg border border-slate-200 bg-slate-50 p-3.5 dark:border-slate-800 dark:bg-slate-950/60 flex items-center justify-between gap-2"
                                >
                                    <div className="min-w-0">
                                        <p className="text-sm font-medium truncate">{p.name}</p>
                                        <p className="text-[11px] font-mono text-slate-500 dark:text-slate-400 truncate">{p.slug}</p>
                                    </div>
                                    <div className="flex items-center gap-1.5 shrink-0">
                                        <Link
                                            href={`/projects/${p.id}/docs`}
                                            className="rounded-md bg-indigo-600 px-2.5 py-1 text-xs font-medium text-white hover:bg-indigo-500"
                                        >
                                            API Docs
                                        </Link>
                                        <a
                                            href={`/projects/${p.id}/openapi.json`}
                                            target="_blank"
                                            rel="noreferrer"
                                            title="OpenAPI 3.0.3 JSON"
                                            className="rounded-md border border-slate-300 p-1 text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                        >
                                            <ExternalLink className="h-3.5 w-3.5" />
                                        </a>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                )}

                <div className={`${cardCls} p-6 space-y-4`}>
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h2 className="text-base font-semibold flex items-center gap-2">
                            <Code2 className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                            Consumer Application Integration
                        </h2>
                        {projects.length > 0 && (
                            <select
                                value={selectedSlug}
                                onChange={(e) => setSelectedSlug(e.target.value)}
                                className="rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-800 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-200"
                            >
                                {projects.map((p) => (
                                    <option key={p.id} value={p.slug}>
                                        Project: {p.name} ({p.slug})
                                    </option>
                                ))}
                            </select>
                        )}
                    </div>

                    <p className="text-sm text-slate-600 dark:text-slate-300">
                        Consumer applications call GateFlow over standard HTTPS—no proprietary SDK is required. Send your project API key in either{' '}
                        <code className="rounded bg-slate-100 px-1.5 py-0.5 text-xs dark:bg-slate-800">Authorization: Bearer gf_live_...</code> or{' '}
                        <code className="rounded bg-slate-100 px-1.5 py-0.5 text-xs dark:bg-slate-800">X-API-Key: gf_live_...</code>.
                    </p>

                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex gap-1.5">
                            {(
                                [
                                    ['curl', 'cURL'],
                                    ['ts', 'TypeScript'],
                                    ['go', 'Go'],
                                    ['python', 'Python'],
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
                        <CopyButton text={snippets[lang]} label="Copy Snippet" />
                    </div>

                    <pre className={codeBoxCls}>{snippets[lang]}</pre>
                </div>

                <div className="grid gap-6 lg:grid-cols-2">
                    <div className={`${cardCls} p-6 space-y-3`}>
                        <h2 className="text-base font-semibold flex items-center gap-2">
                            <KeyRound className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                            API Keys, Scopes &amp; Zero-Downtime Rotation
                        </h2>
                        <ul className="list-disc pl-5 space-y-2 text-sm text-slate-600 dark:text-slate-300">
                            <li>
                                Keys follow <code className="font-mono text-xs">gf_live_&lt;prefix&gt;_&lt;secret&gt;</code> or{' '}
                                <code className="font-mono text-xs">gf_test_&lt;prefix&gt;_&lt;secret&gt;</code> and are shown only once at creation.
                            </li>
                            <li>
                                Scopes support exact names (<code className="font-mono text-xs">payments:read</code>), namespace wildcards (
                                <code className="font-mono text-xs">payments:*</code>), and global wildcards (<code className="font-mono text-xs">*</code>).
                            </li>
                            <li>
                                Click <strong>Rotate</strong> to issue a new overlapping key, deploy it to consumers, then <strong>Revoke</strong> the old key—revocation invalidates Redis immediately.
                            </li>
                            <li>
                                Pass <code className="font-mono text-xs">Idempotency-Key</code> on <code className="font-mono text-xs">POST</code>/<code className="font-mono text-xs">PATCH</code> requests to allow safe gateway retries on transient upstream failures.
                            </li>
                        </ul>
                    </div>

                    <div className={`${cardCls} p-6 space-y-3`}>
                        <h2 className="text-base font-semibold flex items-center gap-2">
                            <ShieldCheck className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                            Rate-Limit Headers &amp; Error Codes
                        </h2>
                        <table className="w-full text-left text-xs">
                            <thead className="text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                <tr>
                                    <th className="py-1.5">Status / Header</th>
                                    <th className="py-1.5">Meaning</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60 text-slate-600 dark:text-slate-300">
                                <tr>
                                    <td className="py-1.5 font-mono">X-RateLimit-Limit / Remaining / Reset</td>
                                    <td className="py-1.5">Window capacity, remaining budget &amp; Unix reset</td>
                                </tr>
                                <tr>
                                    <td className="py-1.5 font-mono">401 invalid_api_key</td>
                                    <td className="py-1.5">Missing, invalid, expired, or revoked key</td>
                                </tr>
                                <tr>
                                    <td className="py-1.5 font-mono">403 insufficient_scope</td>
                                    <td className="py-1.5">Key lacks required scope for matched route</td>
                                </tr>
                                <tr>
                                    <td className="py-1.5 font-mono">429 rate_limit_exceeded / quota_exceeded</td>
                                    <td className="py-1.5">Wait Retry-After seconds or upgrade monthly quota</td>
                                </tr>
                                <tr>
                                    <td className="py-1.5 font-mono">502 / 503 / 504</td>
                                    <td className="py-1.5">Upstream/SSRF error, circuit open, or timeout</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </div>

                <div className={`${cardCls} p-6 space-y-3`}>
                    <div className="flex items-center justify-between gap-2">
                        <h2 className="text-base font-semibold flex items-center gap-2">
                            <Webhook className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                            Verifying Signed Outbound Webhooks
                        </h2>
                        <CopyButton text={webhookSnippet} label="Copy Verifier" />
                    </div>
                    <p className="text-sm text-slate-600 dark:text-slate-300">
                        Quota threshold events (50%, 80%, 90%, 100%) include{' '}
                        <code className="rounded bg-slate-100 px-1.5 py-0.5 text-xs dark:bg-slate-800">X-GateFlow-Signature</code> computed as{' '}
                        <code className="font-mono text-xs">HMAC-SHA256(secret, &quot;&lt;timestamp&gt;.&lt;raw_body&gt;&quot;)</code>:
                    </p>
                    <pre className={codeBoxCls}>{webhookSnippet}</pre>
                </div>
            </div>
        </AppLayout>
    );
}
