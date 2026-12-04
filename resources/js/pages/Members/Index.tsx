import { Form, Head, Link, router } from '@inertiajs/react';
import { Trash2, UserPlus } from 'lucide-react';
import { useState } from 'react';
import ConfirmDialog from '../../components/ConfirmDialog';
import AppLayout from '../../layouts/AppLayout';

interface Member {
    id: number;
    user_id: number;
    role: string;
    user?: { name: string; email: string };
}

const inputCls =
    'rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function MembersIndex({
    organization,
    members,
}: {
    organization: { id: number; name: string };
    members: Member[];
}) {
    const [target, setTarget] = useState<Member | null>(null);

    return (
        <AppLayout>
            <Head title={`Team Members — ${organization.name}`} />
            <div className="mx-auto max-w-5xl space-y-6">
                <div>
                    <Link href={`/organizations/${organization.id}`} className="text-xs text-indigo-600 dark:text-indigo-400 hover:underline">
                        &larr; {organization.name}
                    </Link>
                    <h1 className="mt-1 text-2xl font-semibold">Team Members ({members.length})</h1>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                    <h2 className="text-sm font-medium flex items-center gap-2 mb-3">
                        <UserPlus className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                        Invite Team Member
                    </h2>
                    <Form action={`/organizations/${organization.id}/invitations`} method="post" className="grid gap-3 sm:grid-cols-3">
                        {({ processing }) => (
                            <>
                                <input name="email" type="email" required placeholder="teammate@company.com" className={inputCls} />
                                <select name="role" defaultValue="developer" className={inputCls}>
                                    <option value="admin">Admin</option>
                                    <option value="developer">Developer</option>
                                    <option value="viewer">Viewer</option>
                                </select>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                                >
                                    Invite
                                </button>
                            </>
                        )}
                    </Form>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none divide-y divide-slate-200 dark:divide-slate-800">
                    {members.map((m) => (
                        <div key={m.id} className="flex flex-wrap items-center justify-between gap-3 p-4">
                            <div>
                                <p className="text-sm font-medium">{m.user?.name}</p>
                                <p className="text-xs text-slate-500 dark:text-slate-400">{m.user?.email}</p>
                            </div>
                            <div className="flex items-center gap-2">
                                <select
                                    value={m.role}
                                    onChange={(e) =>
                                        router.patch(`/organizations/${organization.id}/members/${m.id}`, {
                                            role: e.target.value,
                                        })
                                    }
                                    className="rounded-lg border border-slate-300 bg-white px-2.5 py-1 text-xs capitalize text-slate-800 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-200"
                                >
                                    <option value="owner">owner</option>
                                    <option value="admin">admin</option>
                                    <option value="developer">developer</option>
                                    <option value="viewer">viewer</option>
                                </select>
                                <button
                                    type="button"
                                    onClick={() => setTarget(m)}
                                    className="rounded-lg p-1.5 text-slate-500 hover:bg-rose-50 hover:text-rose-600 dark:text-slate-400 dark:hover:bg-rose-500/10 dark:hover:text-rose-400"
                                >
                                    <Trash2 className="h-4 w-4" />
                                </button>
                            </div>
                        </div>
                    ))}
                </div>
            </div>

            <ConfirmDialog
                open={target !== null}
                title="Remove Member"
                message={`Remove ${target?.user?.email ?? 'this member'} from ${organization.name}?`}
                confirmLabel="Remove"
                onCancel={() => setTarget(null)}
                onConfirm={() => {
                    if (target) {
                        router.delete(`/organizations/${organization.id}/members/${target.id}`);
                    }
                    setTarget(null);
                }}
            />
        </AppLayout>
    );
}
