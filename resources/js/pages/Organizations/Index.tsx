import { Form, Head, Link, router } from '@inertiajs/react';
import { Building2, Plus } from 'lucide-react';
import AppLayout from '../../layouts/AppLayout';

interface Organization {
    id: number;
    uuid: string;
    name: string;
    slug: string;
    billing_email: string | null;
}

const inputCls =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 placeholder:text-slate-400 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function OrganizationsIndex({ organizations }: { organizations: Organization[] }) {
    return (
        <AppLayout>
            <Head title="Organizations — GateFlow" />
            <div className="mx-auto max-w-5xl space-y-6">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Organizations</h1>
                    <p className="text-sm text-slate-500 dark:text-slate-400">Switch between isolated tenant workspaces or provision a new organization.</p>
                </div>

                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {organizations.map((org) => (
                        <div
                            key={org.id}
                            className="rounded-xl border border-slate-200 bg-white p-5 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none flex flex-col justify-between gap-4"
                        >
                            <div>
                                <div className="flex items-center gap-2">
                                    <Building2 className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                                    <h2 className="font-medium truncate">{org.name}</h2>
                                </div>
                                <p className="mt-1 text-xs font-mono text-slate-500 dark:text-slate-400">{org.slug}</p>
                                {org.billing_email && <p className="mt-1 text-xs text-slate-500">{org.billing_email}</p>}
                            </div>
                            <div className="flex items-center gap-2">
                                <button
                                    type="button"
                                    onClick={() => router.post(`/organizations/${org.id}/switch`)}
                                    className="rounded-lg bg-indigo-50 px-3 py-1.5 text-xs font-medium text-indigo-700 hover:bg-indigo-100 dark:bg-indigo-600/20 dark:text-indigo-300 dark:hover:bg-indigo-600/30"
                                >
                                    Switch Active
                                </button>
                                <Link
                                    href={`/organizations/${org.id}`}
                                    className="rounded-lg border border-slate-300 px-3 py-1.5 text-xs text-slate-700 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                                >
                                    Manage
                                </Link>
                            </div>
                        </div>
                    ))}
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                    <h2 className="text-base font-medium flex items-center gap-2">
                        <Plus className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                        Create Organization
                    </h2>
                    <Form action="/organizations" method="post" className="mt-4 grid gap-3 sm:grid-cols-3">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <input name="name" type="text" required placeholder="Organization Name" className={inputCls} />
                                    {errors.name && <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>}
                                </div>
                                <div>
                                    <input
                                        name="billing_email"
                                        type="email"
                                        placeholder="Billing / Alert Email (optional)"
                                        className={inputCls}
                                    />
                                    {errors.billing_email && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.billing_email}</p>
                                    )}
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                                >
                                    {processing ? 'Creating...' : 'Create Organization'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </AppLayout>
    );
}
