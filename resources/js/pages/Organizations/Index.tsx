import { Form, Head, Link } from '@inertiajs/react';

interface Organization {
    id: number;
    uuid: string;
    name: string;
    slug: string;
    billing_email: string | null;
}

interface Props {
    organizations: Organization[];
}

export default function OrganizationsIndex({ organizations }: Props) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title="Organizations — GateFlow" />
            <div className="mx-auto max-w-4xl space-y-6">
                <div className="flex items-center justify-between">
                    <div>
                        <h1 className="text-2xl font-semibold">Organizations</h1>
                        <p className="text-sm text-slate-400">Select or create an organization workspace</p>
                    </div>
                    <Form action="/logout" method="post">
                        {() => (
                            <button
                                type="submit"
                                className="rounded-lg border border-slate-700 px-3 py-1.5 text-sm text-slate-300 hover:bg-slate-800"
                            >
                                Sign out
                            </button>
                        )}
                    </Form>
                </div>

                <div className="grid gap-4 sm:grid-cols-2">
                    {organizations.map((org) => (
                        <Link
                            key={org.id}
                            href={`/organizations/${org.id}`}
                            className="rounded-xl border border-slate-800 bg-slate-900 p-5 hover:border-indigo-500/60 transition"
                        >
                            <h2 className="text-lg font-medium">{org.name}</h2>
                            <p className="mt-1 text-xs font-mono text-slate-400">{org.slug}</p>
                        </Link>
                    ))}
                </div>

                <div className="rounded-xl border border-slate-800 bg-slate-900 p-6">
                    <h2 className="text-lg font-medium">Create Organization</h2>
                    <Form action="/organizations" method="post" className="mt-4 flex gap-3">
                        {({ processing }) => (
                            <>
                                <input
                                    name="name"
                                    type="text"
                                    required
                                    placeholder="New Organization Name"
                                    className="flex-1 rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100 focus:border-indigo-500 focus:outline-none"
                                />
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                                >
                                    Create
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </div>
        </div>
    );
}
