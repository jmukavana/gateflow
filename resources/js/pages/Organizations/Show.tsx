import { Head, Link } from '@inertiajs/react';

interface Organization {
    id: number;
    uuid: string;
    name: string;
    slug: string;
    billing_email: string | null;
}

interface Member {
    id: number;
    user_id: number;
    role: string;
    user?: {
        id: number;
        name: string;
        email: string;
    };
}

interface Props {
    organization: Organization;
    members: Member[];
}

export default function OrganizationsShow({ organization, members }: Props) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title={`${organization.name} — GateFlow`} />
            <div className="mx-auto max-w-4xl space-y-6">
                <div className="flex items-center justify-between">
                    <div>
                        <Link href="/organizations" className="text-xs text-indigo-400 hover:underline">
                            &larr; All Organizations
                        </Link>
                        <h1 className="mt-1 text-2xl font-semibold">{organization.name}</h1>
                        <p className="text-xs font-mono text-slate-400">{organization.slug}</p>
                    </div>
                </div>

                <div className="rounded-xl border border-slate-800 bg-slate-900 p-6">
                    <h2 className="text-lg font-medium mb-4">Members ({members.length})</h2>
                    <div className="divide-y divide-slate-800">
                        {members.map((m) => (
                            <div key={m.id} className="flex items-center justify-between py-3">
                                <div>
                                    <p className="text-sm font-medium">{m.user?.name ?? `User #${m.user_id}`}</p>
                                    <p className="text-xs text-slate-400">{m.user?.email}</p>
                                </div>
                                <span className="rounded-full bg-slate-800 px-2.5 py-0.5 text-xs font-medium capitalize text-slate-300">
                                    {m.role}
                                </span>
                            </div>
                        ))}
                    </div>
                </div>
            </div>
        </div>
    );
}
