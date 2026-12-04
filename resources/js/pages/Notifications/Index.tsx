import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

interface NotificationLog {
    id: number;
    channel: string;
    event_type: string;
    recipient: string;
    threshold_percent: number | null;
    status: string;
    created_at: string;
}

interface Prefs {
    email_enabled: boolean;
    webhook_enabled: boolean;
}

const cardCls = 'rounded-xl border border-slate-200 bg-white shadow-xs dark:border-slate-800 dark:bg-slate-900/70 dark:shadow-none';

export default function NotificationsIndex({
    logs = [],
    preferences,
}: {
    logs?: NotificationLog[];
    preferences?: Prefs;
}) {
    const [emailEnabled, setEmailEnabled] = useState(preferences?.email_enabled ?? true);
    const [webhookEnabled, setWebhookEnabled] = useState(preferences?.webhook_enabled ?? true);

    const savePrefs = (e: React.FormEvent) => {
        e.preventDefault();
        router.put('/notifications/preferences', {
            email_enabled: emailEnabled,
            webhook_enabled: webhookEnabled,
            thresholds: [50, 80, 90, 100],
        });
    };

    return (
        <AppLayout>
            <Head title="Notifications — GateFlow" />
            <div className="mx-auto max-w-6xl space-y-6">
                <h1 className="text-2xl font-semibold tracking-tight">Notifications &amp; Alert Preferences</h1>

                <form onSubmit={savePrefs} className={`${cardCls} p-6 space-y-4`}>
                    <h2 className="text-base font-medium">Delivery Channels (50% / 80% / 90% / 100% Quota Alerts)</h2>
                    <div className="flex flex-wrap gap-6 text-sm">
                        <label className="inline-flex items-center gap-2 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={emailEnabled}
                                onChange={(e) => setEmailEnabled(e.target.checked)}
                                className="rounded border-slate-300 dark:border-slate-700"
                            />
                            <span>Email Alerts</span>
                        </label>
                        <label className="inline-flex items-center gap-2 cursor-pointer">
                            <input
                                type="checkbox"
                                checked={webhookEnabled}
                                onChange={(e) => setWebhookEnabled(e.target.checked)}
                                className="rounded border-slate-300 dark:border-slate-700"
                            />
                            <span>Webhook Alerts</span>
                        </label>
                    </div>
                    <button
                        type="submit"
                        className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                    >
                        Save Preferences
                    </button>
                </form>

                <div className={`${cardCls} p-5 overflow-x-auto`}>
                    <h2 className="text-sm font-medium mb-3">Notification History ({logs.length})</h2>
                    {logs.length === 0 ? (
                        <p className="text-sm text-slate-500 dark:text-slate-400">No notifications sent yet.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                                <tr>
                                    <th className="py-2">Channel</th>
                                    <th className="py-2">Event</th>
                                    <th className="py-2">Recipient</th>
                                    <th className="py-2">Status</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-200 dark:divide-slate-800/60">
                                {logs.map((l) => (
                                    <tr key={l.id}>
                                        <td className="py-2 capitalize">{l.channel}</td>
                                        <td className="py-2 font-mono text-xs">{l.event_type}</td>
                                        <td className="py-2">{l.recipient}</td>
                                        <td className="py-2 capitalize">{l.status}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}
