import { Form, Head, Link, router, usePage } from '@inertiajs/react';
import { Trash2, UserPlus } from 'lucide-react';
import { useState } from 'react';
import ConfirmDialog from '../../components/ConfirmDialog';
import CopyButton from '../../components/CopyButton';
import AppLayout from '../../layouts/AppLayout';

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
    user?: { id: number; name: string; email: string };
}

interface Invitation {
    id: number;
    email: string;
    role: string;
    expires_at: string;
}

const inputCls =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100';

export default function OrganizationsShow({
    organization,
    members,
    invitations = [],
}: {
    organization: Organization;
    members: Member[];
    invitations?: Invitation[];
}) {
    const { flash } = usePage<{ flash?: Record<string, unknown> }>();
    const inviteToken = typeof flash?.invitation_token === 'string' ? flash.invitation_token : null;
    const [confirmDeleteOrg, setConfirmDeleteOrg] = useState(false);
    const [memberToRemove, setMemberToRemove] = useState<Member | null>(null);

    return (
        <AppLayout>
            <Head title={`${organization.name} — GateFlow`} />
            <div className="mx-auto max-w-5xl space-y-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <div>
                        <Link href="/organizations" className="text-xs text-indigo-600 dark:text-indigo-400 hover:underline">
                            &larr; All Organizations
                        </Link>
                        <h1 className="mt-1 text-2xl font-semibold">{organization.name}</h1>
                        <p className="text-xs font-mono text-slate-500 dark:text-slate-400">{organization.slug}</p>
                    </div>
                    <button
                        type="button"
                        onClick={() => setConfirmDeleteOrg(true)}
                        className="inline-flex items-center gap-1.5 rounded-lg border border-rose-300 px-3 py-1.5 text-xs font-medium text-rose-600 hover:bg-rose-50 dark:border-rose-500/40 dark:text-rose-400 dark:hover:bg-rose-500/10"
                    >
                        <Trash2 className="h-3.5 w-3.5" />
                        Delete Organization
                    </button>
                </div>

                {inviteToken && (
                    <div className="rounded-xl border border-amber-300 bg-amber-50 p-4 dark:border-amber-500/40 dark:bg-amber-500/10 flex items-center justify-between gap-4">
                        <div className="min-w-0">
                            <p className="text-sm font-medium text-amber-800 dark:text-amber-300">Invitation created — share this accept token once:</p>
                            <code className="mt-1 block truncate text-xs text-amber-900 dark:text-amber-200">{inviteToken}</code>
                        </div>
                        <CopyButton text={inviteToken} label="Copy Token" />
                    </div>
                )}

                <div className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none">
                    <h2 className="text-base font-medium mb-4">Organization Details</h2>
                    <Form action={`/organizations/${organization.id}`} method="put" className="grid gap-3 sm:grid-cols-3">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Name</label>
                                    <input name="name" defaultValue={organization.name} required className={inputCls} />
                                    {errors.name && <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>}
                                </div>
                                <div>
                                    <label className="block text-xs text-slate-500 dark:text-slate-400 mb-1">Billing / Alert Email</label>
                                    <input
                                        name="billing_email"
                                        type="email"
                                        defaultValue={organization.billing_email ?? ''}
                                        className={inputCls}
                                    />
                                    {errors.billing_email && (
                                        <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.billing_email}</p>
                                    )}
                                </div>
                                <div className="flex items-end">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="w-full rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                                    >
                                        {processing ? 'Saving...' : 'Save Changes'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </div>

                <div className="rounded-xl border border-slate-200 bg-white p-6 shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none space-y-5">
                    <h2 className="text-base font-medium">Members ({members.length})</h2>

                    <div className="divide-y divide-slate-200 dark:divide-slate-800">
                        {members.map((m) => (
                            <div key={m.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                <div>
                                    <p className="text-sm font-medium">{m.user?.name ?? `User #${m.user_id}`}</p>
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
                                        onClick={() => setMemberToRemove(m)}
                                        className="rounded-lg p-1.5 text-slate-500 hover:bg-rose-50 hover:text-rose-600 dark:text-slate-400 dark:hover:bg-rose-500/10 dark:hover:text-rose-400"
                                        title="Remove member"
                                    >
                                        <Trash2 className="h-4 w-4" />
                                    </button>
                                </div>
                            </div>
                        ))}
                    </div>

                    <div className="border-t border-slate-200 dark:border-slate-800 pt-5">
                        <h3 className="text-sm font-medium flex items-center gap-2 mb-3">
                            <UserPlus className="h-4 w-4 text-indigo-600 dark:text-indigo-400" />
                            Invite Member
                        </h3>
                        <Form action={`/organizations/${organization.id}/invitations`} method="post" className="grid gap-3 sm:grid-cols-3">
                            {({ errors, processing }) => (
                                <>
                                    <div>
                                        <input name="email" type="email" required placeholder="developer@company.com" className={inputCls} />
                                        {errors.email && <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>}
                                    </div>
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
                                        Send Invitation
                                    </button>
                                </>
                            )}
                        </Form>
                    </div>

                    {invitations.length > 0 && (
                        <div className="border-t border-slate-200 dark:border-slate-800 pt-4">
                            <h3 className="text-xs uppercase tracking-wider text-slate-500 dark:text-slate-400 mb-2">Pending Invitations</h3>
                            <div className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                {invitations.map((inv) => (
                                    <div key={inv.id} className="flex items-center justify-between py-2 text-sm">
                                        <span>
                                            {inv.email} <span className="text-xs text-slate-500 dark:text-slate-400 capitalize">({inv.role})</span>
                                        </span>
                                        <button
                                            type="button"
                                            onClick={() => router.delete(`/organizations/${organization.id}/invitations/${inv.id}`)}
                                            className="text-xs text-rose-600 dark:text-rose-400 hover:underline"
                                        >
                                            Cancel
                                        </button>
                                    </div>
                                ))}
                            </div>
                        </div>
                    )}
                </div>
            </div>

            <ConfirmDialog
                open={confirmDeleteOrg}
                title="Delete Organization"
                message={`Permanently delete "${organization.name}" and all its projects, API keys, and analytics?`}
                confirmLabel="Delete Organization"
                onCancel={() => setConfirmDeleteOrg(false)}
                onConfirm={() => {
                    setConfirmDeleteOrg(false);
                    router.delete(`/organizations/${organization.id}`);
                }}
            />

            <ConfirmDialog
                open={memberToRemove !== null}
                title="Remove Member"
                message={`Remove ${memberToRemove?.user?.email ?? 'this member'} from ${organization.name}?`}
                confirmLabel="Remove"
                onCancel={() => setMemberToRemove(null)}
                onConfirm={() => {
                    if (memberToRemove) {
                        router.delete(`/organizations/${organization.id}/members/${memberToRemove.id}`);
                    }
                    setMemberToRemove(null);
                }}
            />
        </AppLayout>
    );
}
