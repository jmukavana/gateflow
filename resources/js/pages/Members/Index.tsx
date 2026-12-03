import { Head, Link } from '@inertiajs/react';

interface Member {
    id: number;
    user_id: number;
    role: string;
    user?: { name: string; email: string };
}

interface Props {
    organization: { id: number; name: string };
    members: Member[];
}

export default function MembersIndex({ organization, members }: Props) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title={`Members — ${organization.name}`} />
            <div className="mx-auto max-w-4xl space-y-4">
                <Link href={`/organizations/${organization.id}`} className="text-xs text-indigo-400 hover:underline">
                    &larr; Back to {organization.name}
                </Link>
                <h1 className="text-2xl font-semibold">{organization.name} Members</h1>
                <div className="rounded-xl border border-slate-800 bg-slate-900 divide-y divide-slate-800">
                    {members.map((m) => (
                        <div key={m.id} className="flex items-center justify-between p-4">
                            <div>
                                <p className="text-sm font-medium">{m.user?.name}</p>
                                <p className="text-xs text-slate-400">{m.user?.email}</p>
                            </div>
                            <span className="text-xs uppercase tracking-wider text-slate-300">{m.role}</span>
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}
