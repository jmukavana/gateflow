import { Form, Head, router } from '@inertiajs/react';
import { Check } from 'lucide-react';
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

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';
const inputCls =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function SettingsIndex({
    organization,
    plans = [],
    subscription,
}: {
    organization: { id: number; name: string; slug: string; billing_email: string | null };
    plans?: Plan[];
    subscription?: Subscription | null;
}) {
    return (
        <AppLayout>
            <Head title="Settings — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <h1 className="text-2xl font-semibold tracking-tight">Organization Settings &amp; Billing</h1>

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
            </div>
        </AppLayout>
    );
}
