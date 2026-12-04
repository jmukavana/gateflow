import { Head, Link, usePage } from '@inertiajs/react';
import {
    Activity,
    ArrowRight,
    CheckCircle2,
    Gauge,
    GitBranch,
    KeyRound,
    Lock,
    Server,
    Shield,
    ShieldCheck,
    Terminal,
    Zap,
} from 'lucide-react';
import ThemeToggle from '../components/ThemeToggle';

interface PageProps {
    auth?: { user?: { id: number; name: string; email: string } };
    laravelVersion?: string;
    [key: string]: unknown;
}

const features = [
    {
        icon: KeyRound,
        title: 'Scoped API Keys & IP Allowlists',
        desc: 'HMAC-SHA256 hashed credentials with zero-downtime grace rotation, multi-pepper verification, granular scopes, and per-key CIDR restrictions.',
    },
    {
        icon: Gauge,
        title: 'Atomic 1-RTT Redis Rate Limiting',
        desc: 'Sliding-window, fixed-window, and token-bucket policies evaluated atomically in a single Lua round-trip with IETF RateLimit headers and concurrency semaphores.',
    },
    {
        icon: GitBranch,
        title: 'Weighted Canary Load Balancing',
        desc: 'Distribute traffic across multi-upstream pools with deterministic weighted routing, automatic circuit-breaker failover, and SSRF dial-time protection.',
    },
    {
        icon: ShieldCheck,
        title: 'SOC 2 Audit Chain & SIEM Export',
        desc: 'Every workspace mutation is cryptographically SHA-256 hash-chained with instant integrity verification and one-click NDJSON SIEM exports.',
    },
    {
        icon: Zap,
        title: 'Stripe-Grade Idempotency & Quotas',
        desc: 'Built-in Idempotency-Key response replay with payload mismatch detection, monthly quota ceilings, and proactive 50/80/90/100% threshold webhooks.',
    },
    {
        icon: Activity,
        title: 'OpenTelemetry & Prometheus Native',
        desc: 'Fine-grained proxy child spans, W3C trace propagation, lock-free SLO latency histograms, and real-time p50/p95/p99 endpoint analytics.',
    },
];

const curlSample = `curl -X POST https://gateway.yourapp.com/api/gw/payments-api/charges \\
  -H "Authorization: Bearer gf_live_9f8a7b6c5d4e_••••••••" \\
  -H "Idempotency-Key: order_2026_0042" \\
  -H "Content-Type: application/json" \\
  -d '{"amount": 4900, "currency": "USD"}'`;

export default function Welcome() {
    const { auth } = usePage<PageProps>().props;
    const isAuthenticated = Boolean(auth?.user);

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
            <Head title="GateFlow — Enterprise Multi-Tenant API Gateway & Rate-Limiting SaaS" />

            <header className="sticky top-0 z-30 border-b border-slate-200/80 bg-white/85 backdrop-blur dark:border-slate-800/80 dark:bg-slate-950/85">
                <div className="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
                    <Link href="/" className="flex items-center gap-2.5 font-semibold tracking-tight">
                        <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-indigo-600 text-white shadow-sm">
                            <Shield className="h-4 w-4" />
                        </span>
                        <span className="text-lg">GateFlow</span>
                        <span className="hidden rounded-full border border-indigo-200 bg-indigo-50 px-2 py-0.5 text-[11px] font-medium text-indigo-700 sm:inline-block dark:border-indigo-500/30 dark:bg-indigo-500/10 dark:text-indigo-300">
                            Enterprise Gateway
                        </span>
                    </Link>

                    <div className="flex items-center gap-3">
                        <ThemeToggle />
                        {isAuthenticated ? (
                            <Link
                                href="/dashboard"
                                className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                            >
                                Open Dashboard
                                <ArrowRight className="h-4 w-4" />
                            </Link>
                        ) : (
                            <>
                                <Link
                                    href="/login"
                                    className="rounded-lg px-3.5 py-2 text-sm font-medium text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-900"
                                >
                                    Sign in
                                </Link>
                                <Link
                                    href="/register"
                                    className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                                >
                                    Get Started
                                    <ArrowRight className="h-4 w-4" />
                                </Link>
                            </>
                        )}
                    </div>
                </div>
            </header>

            <main>
                <section className="relative overflow-hidden border-b border-slate-200 dark:border-slate-800/80">
                    <div className="mx-auto grid max-w-6xl gap-10 px-6 py-20 lg:grid-cols-12 lg:items-center">
                        <div className="lg:col-span-7 space-y-6">
                            <div className="inline-flex items-center gap-2 rounded-full border border-emerald-200 bg-emerald-50 px-3 py-1 text-xs font-medium text-emerald-800 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-300">
                                <CheckCircle2 className="h-3.5 w-3.5" />
                                Sub-2ms L1/L2 Cached Data Plane · Zero Postgres on Hot Path
                            </div>

                            <h1 className="text-4xl font-bold tracking-tight sm:text-5xl leading-tight">
                                Enterprise API Gateway,{' '}
                                <span className="text-indigo-600 dark:text-indigo-400">Rate Limiting &amp; Quotas</span> in one binary.
                            </h1>

                            <p className="max-w-2xl text-base text-slate-600 dark:text-slate-300 leading-relaxed">
                                Put GateFlow in front of your microservices to enforce scoped API keys, CIDR allowlists, atomic Redis rate limits,
                                concurrency caps, idempotent retries, weighted canary pools, and SOC 2 hash-chained audit logs—without touching
                                upstream code.
                            </p>

                            <div className="flex flex-wrap items-center gap-3 pt-2">
                                <Link
                                    href={isAuthenticated ? '/dashboard' : '/register'}
                                    className="inline-flex items-center gap-2 rounded-lg bg-indigo-600 px-5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500"
                                >
                                    {isAuthenticated ? 'Go to Workspace' : 'Create Free Workspace'}
                                    <ArrowRight className="h-4 w-4" />
                                </Link>
                                <Link
                                    href={isAuthenticated ? '/docs' : '/login'}
                                    className="inline-flex items-center gap-2 rounded-lg border border-slate-300 bg-white px-5 py-2.5 text-sm font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                                >
                                    <Terminal className="h-4 w-4" />
                                    Integration Guide
                                </Link>
                            </div>
                        </div>

                        <div className="lg:col-span-5">
                            <div className="overflow-hidden rounded-2xl border border-slate-200 bg-slate-900 text-slate-100 shadow-xl dark:border-slate-800">
                                <div className="flex items-center justify-between border-b border-slate-800 px-4 py-3 text-xs text-slate-400">
                                    <span className="flex items-center gap-2 font-mono">
                                        <span className="h-2.5 w-2.5 rounded-full bg-rose-500" />
                                        <span className="h-2.5 w-2.5 rounded-full bg-amber-500" />
                                        <span className="h-2.5 w-2.5 rounded-full bg-emerald-500" />
                                        gateway-request.sh
                                    </span>
                                    <span className="rounded bg-emerald-500/15 px-2 py-0.5 text-[11px] text-emerald-300">HTTP/2 · TLS 1.3</span>
                                </div>
                                <pre className="overflow-x-auto p-4 text-xs leading-relaxed text-indigo-200 font-mono">{curlSample}</pre>
                                <div className="border-t border-slate-800 bg-slate-950/80 px-4 py-3 font-mono text-[11px] text-slate-400 space-y-1">
                                    <div className="text-emerald-400">HTTP/2 201 Created</div>
                                    <div>RateLimit-Policy: &quot;org-1&quot;;q=1000;w=60</div>
                                    <div>RateLimit: &quot;org-1&quot;;r=999;t=58</div>
                                    <div>X-Trace-Id: 4bf92f3577b34da6a3ce929d0e0e4736</div>
                                </div>
                            </div>
                        </div>
                    </div>
                </section>

                <section className="mx-auto max-w-6xl px-6 py-16">
                    <div className="mb-10 max-w-2xl">
                        <h2 className="text-2xl font-semibold tracking-tight">Built for Production Security &amp; High Throughput</h2>
                        <p className="mt-2 text-sm text-slate-600 dark:text-slate-400">
                            Engineered in Go with PostgreSQL, Redis Lua scripts, AES-256-GCM secret envelopes, and Kubernetes-ready Helm charts.
                        </p>
                    </div>

                    <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                        {features.map((f) => {
                            const Icon = f.icon;
                            return (
                                <div
                                    key={f.title}
                                    className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none"
                                >
                                    <div className="mb-3 inline-flex h-9 w-9 items-center justify-center rounded-lg bg-indigo-50 text-indigo-600 dark:bg-indigo-500/15 dark:text-indigo-400">
                                        <Icon className="h-4.5 w-4.5" />
                                    </div>
                                    <h3 className="text-sm font-semibold">{f.title}</h3>
                                    <p className="mt-1.5 text-xs leading-relaxed text-slate-600 dark:text-slate-400">{f.desc}</p>
                                </div>
                            );
                        })}
                    </div>
                </section>

                <section className="border-t border-slate-200 bg-white py-12 dark:border-slate-800/80 dark:bg-slate-900/40">
                    <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-6 px-6">
                        <div className="flex flex-wrap items-center gap-6 text-xs text-slate-600 dark:text-slate-400">
                            <span className="inline-flex items-center gap-1.5">
                                <Lock className="h-3.5 w-3.5 text-indigo-500" /> AES-256-GCM Webhook Secrets
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <Server className="h-3.5 w-3.5 text-indigo-500" /> PostgreSQL RLS Ready
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <ShieldCheck className="h-3.5 w-3.5 text-indigo-500" /> Management REST API (/api/v1)
                            </span>
                        </div>
                        <p className="text-xs text-slate-500 dark:text-slate-400">GateFlow Multi-Tenant API Gateway Platform</p>
                    </div>
                </section>
            </main>
        </div>
    );
}
