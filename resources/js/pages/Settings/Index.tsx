import { Head } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

interface Plan {
    id: number;
    name: string;
    requests_per_minute: number;
    monthly_quota: number;
    max_concurrency: number;
}

export default function SettingsIndex({
    organization,
    plans,
}: {
    organization: { name: string; slug: string; billing_email: string | null };
    plans: Plan[];
}) {
    return (
        <AppLayout>
            <Head title="Settings — GateFlow" />
            <div className="space-y-6">
                <h1 className="text-2xl font-semibold">Organization Settings</h1>
                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5 space-y-2">
                    <p className="text-sm">
                        <span className="text-slate-400">Organization:</span> {organization.name}
                    </p>
                    <p className="text-sm">
                        <span className="text-slate-400">Slug:</span> <code>{organization.slug}</code>
                    </p>
                    <p className="text-sm">
                        <span className="text-slate-400">Billing Email:</span> {organization.billing_email ?? 'Not set'}
                    </p>
                </div>

                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                    <h2 className="text-lg font-medium mb-4">Available Plans</h2>
                    <div className="grid gap-4 sm:grid-cols-3">
                        {plans.map((p) => (
                            <div key={p.id} className="rounded-lg border border-slate-800 bg-slate-950/60 p-4">
                                <h3 className="font-semibold">{p.name}</h3>
                                <p className="mt-2 text-xs text-slate-400">{p.requests_per_minute} req/min</p>
                                <p className="text-xs text-slate-400">{p.monthly_quota.toLocaleString()} req/month</p>
                                <p className="text-xs text-slate-400">{p.max_concurrency} concurrent</p>
                            </div>
                        ))}
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}
