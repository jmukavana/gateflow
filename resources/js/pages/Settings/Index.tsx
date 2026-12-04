import { Form, Head, router, useForm, usePage } from '@inertiajs/react';
import { AlertTriangle, Check, Download, KeyRound, ShieldCheck, Terminal, Trash2 } from 'lucide-react';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';

interface Plan {
    id: number;
    name: string;
    slug: string;
    requests_per_minute: number;
    monthly_quota: number;
    max_concurrency: number;
}

interface Subscription {
    id: number;
    plan_id: number;
    status: string;
    provider: string;
}

interface AuditChainReport {
    valid: boolean;
    checked: number;
    broken_log_id?: number;
}

interface ManagementToken {
    id: number;
    name: string;
    prefix: string;
    scopes: string | null;
    revoked_at: string | null;
    created_at: string;
}

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';
const inputCls =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function SettingsIndex({
    organization,
    plans = [],
    subscription,
    auditChain,
    managementTokens = [],
}: {
    organization: { id: number; name: string; slug: string; billing_email: string | null };
    plans?: Plan[];
    subscription?: Subscription | null;
    auditChain?: AuditChainReport;
    managementTokens?: ManagementToken[];
}) {
    const { flash } = usePage<{ flash?: Record<string, unknown> }>();
    const createdToken = typeof flash?.created_mgmt_token === 'string' ? flash.created_mgmt_token : null;

    const tokenForm = useForm({
        name: '',
        scopesText: 'projects:read, projects:write, routes:read, routes:write, audit:read',
    });

    const submitToken = (e: React.FormEvent) => {
        e.preventDefault();
        const scopes = tokenForm.data.scopesText
            .split(',')
            .map((s) => s.trim())
            .filter(Boolean);
        router.post(
            '/settings/tokens',
            { name: tokenForm.data.name, scopes },
            { onSuccess: () => tokenForm.reset('name') },
        );
    };

    return (
        <AppLayout>
            <Head title="Settings — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <h1 className="text-2xl font-semibold tracking-tight">Organization Settings, Billing &amp; Compliance</h1>

                {createdToken && (
                    <div className="rounded-xl border border-amber-300 bg-amber-50 p-4 dark:border-amber-500/40 dark:bg-amber-500/10 space-y-2">
                        <div className="flex items-center justify-between gap-3">
                            <p className="text-sm font-medium text-amber-800 dark:text-amber-300">
                                Copy this Management API token now — it will never be shown again:
                            </p>
                            <CopyButton text={createdToken} label="Copy Management Token" />
                        </div>
                        <code className="block break-all rounded border border-amber-200 bg-white p-2.5 text-xs text-amber-900 dark:border-transparent dark:bg-slate-950 dark:text-amber-200">
                            {createdToken}
                        </code>
                    </div>
                )}

                <div className={`${cardCls} p-6`}>
                    <h2 className="text-base font-medium mb-4">Workspace Profile</h2>
                    <Form action={`/organizations/${organization.id}`} method="put" className="grid gap-3 sm:grid-cols-3">
                        {({ processing }) => (
                            <>
                                <div>
                                    <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Organization Name</label>
                                    <input name="name" defaultValue={organization.name} required className={inputCls} />
                                </div>
                                <div>
                                    <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Billing &amp; Alert Email</label>
                                    <input
                                        name="billing_email"
                                        type="email"
                                        defaultValue={organization.billing_email ?? ''}
                                        className={inputCls}
                                    />
                                </div>
                                <div className="flex items-end">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                                    >
                                        Update Workspace
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </div>

                <div className={`${cardCls} p-6`}>
                    <h2 className="text-base font-medium mb-4">Subscription Plans</h2>
                    <div className="grid gap-4 sm:grid-cols-3">
                        {plans.map((p) => {
                            const isCurrent = subscription?.plan_id === p.id;
                            return (
                                <div
                                    key={p.id}
                                    className={`rounded-xl border p-5 flex flex-col justify-between gap-4 ${
                                        isCurrent
                                            ? 'border-indigo-500 bg-indigo-50 dark:bg-indigo-500/10'
                                            : 'border-slate-200 bg-slate-50 dark:border-slate-800 dark:bg-slate-950/60'
                                    }`}
                                >
                                    <div>
                                        <div className="flex items-center justify-between">
                                            <h3 className="font-semibold text-base">{p.name}</h3>
                                            {isCurrent && (
                                                <span className="inline-flex items-center gap-1 rounded-full bg-indigo-600 px-2 py-0.5 text-[11px] font-medium text-white">
                                                    <Check className="h-3 w-3" /> Active
                                                </span>
                                            )}
                                        </div>
                                        <ul className="mt-3 space-y-1.5 text-xs text-slate-600 dark:text-slate-300">
                                            <li>{p.requests_per_minute.toLocaleString()} requests / minute</li>
                                            <li>{p.monthly_quota.toLocaleString()} requests / month</li>
                                            <li>{p.max_concurrency} concurrent requests</li>
                                        </ul>
                                    </div>
                                    <button
                                        type="button"
                                        disabled={isCurrent}
                                        onClick={() => router.put('/settings/plan', { plan_id: p.id })}
                                        className="w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-100 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                                    >
                                        {isCurrent ? 'Current Plan' : `Switch to ${p.name}`}
                                    </button>
                                </div>
                            );
                        })}
                    </div>
                </div>

                <div className={`${cardCls} p-6 space-y-4`}>
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div>
                            <h2 className="text-base font-medium flex items-center gap-2">
                                <ShieldCheck className="h-4.5 w-4.5 text-emerald-600 dark:text-emerald-400" />
                                SOC 2 Audit Log Hash Chain &amp; SIEM Export
                            </h2>
                            <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                                Every administrative mutation is linked via SHA-256 hash chaining so tampering is cryptographically detectable.
                            </p>
                        </div>
                        <a
                            href="/settings/audit-logs/export"
                            className="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3.5 py-2 text-xs font-medium text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                        >
                            <Download className="h-3.5 w-3.5" />
                            Export SIEM NDJSON
                        </a>
                    </div>

                    {auditChain && (
                        <div
                            className={`flex items-center gap-2.5 rounded-lg border px-4 py-3 text-xs ${
                                auditChain.valid
                                    ? 'border-emerald-200 bg-emerald-50 text-emerald-800 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-300'
                                    : 'border-rose-200 bg-rose-50 text-rose-800 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-300'
                            }`}
                        >
                            {auditChain.valid ? <ShieldCheck className="h-4 w-4 shrink-0" /> : <AlertTriangle className="h-4 w-4 shrink-0" />}
                            <span>
                                {auditChain.valid
                                    ? `Integrity verified — ${auditChain.checked.toLocaleString()} hash-chained audit entries intact.`
                                    : `Chain integrity mismatch detected at audit log ID #${auditChain.broken_log_id}.`}
                            </span>
                        </div>
                    )}
                </div>

                <div className={`${cardCls} p-6 space-y-5`}>
                    <div>
                        <h2 className="text-base font-medium flex items-center gap-2">
                            <Terminal className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                            Organization Management API Tokens (<code className="text-xs">/api/v1/*</code>)
                        </h2>
                        <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                            Issue scoped <code className="font-mono">gfm_...</code> bearer tokens for Terraform, GitOps pipelines, and automated SIEM
                            polling.
                        </p>
                    </div>

                    <form onSubmit={submitToken} className="grid gap-3 sm:grid-cols-3">
                        <input
                            value={tokenForm.data.name}
                            onChange={(e) => tokenForm.setData('name', e.target.value)}
                            placeholder="Token Name (e.g. GitHub Actions CI)"
                            required
                            className={inputCls}
                        />
                        <input
                            value={tokenForm.data.scopesText}
                            onChange={(e) => tokenForm.setData('scopesText', e.target.value)}
                            placeholder="projects:read, routes:write, audit:read"
                            className={inputCls}
                        />
                        <button
                            type="submit"
                            className="inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                        >
                            <KeyRound className="h-4 w-4" />
                            Issue Management Token
                        </button>
                    </form>

                    {managementTokens.length === 0 ? (
                        <p className="text-xs text-slate-500 dark:text-slate-400">No management API tokens created yet.</p>
                    ) : (
                        <div className="divide-y divide-slate-200 dark:divide-slate-800/60">
                            {managementTokens.map((t) => (
                                <div key={t.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
                                    <div>
                                        <p className="font-medium">
                                            {t.name}{' '}
                                            <span
                                                className={`ml-1 text-xs ${
                                                    t.revoked_at ? 'text-rose-600 dark:text-rose-400' : 'text-emerald-600 dark:text-emerald-400'
                                                }`}
                                            >
                                                ({t.revoked_at ? 'Revoked' : 'Active'})
                                            </span>
                                        </p>
                                        <p className="text-xs font-mono text-slate-500 dark:text-slate-400">
                                            {t.prefix}_•••••••• {t.scopes ? `· ${t.scopes}` : ''}
                                        </p>
                                    </div>
                                    {!t.revoked_at && (
                                        <button
                                            type="button"
                                            onClick={() => router.delete(`/settings/tokens/${t.id}`)}
                                            className="inline-flex items-center gap-1 rounded-lg border border-rose-300 px-2.5 py-1 text-xs text-rose-600 hover:bg-rose-50 dark:border-rose-500/40 dark:text-rose-400 dark:hover:bg-rose-500/10"
                                        >
                                            <Trash2 className="h-3.5 w-3.5" />
                                            Revoke
                                        </button>
                                    )}
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}
