import { Head } from '@inertiajs/react';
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

export default function NotificationsIndex({ logs }: { logs: NotificationLog[] }) {
    return (
        <AppLayout>
            <Head title="Notifications — GateFlow" />
            <div className="space-y-6">
                <h1 className="text-2xl font-semibold">Notifications</h1>
                <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
                    {logs.length === 0 ? (
                        <p className="text-sm text-slate-400">No notifications sent yet.</p>
                    ) : (
                        <table className="w-full text-left text-sm">
                            <thead className="text-xs uppercase text-slate-400 border-b border-slate-800">
                                <tr>
                                    <th className="py-2">Channel</th>
                                    <th className="py-2">Event</th>
                                    <th className="py-2">Recipient</th>
                                    <th className="py-2">Status</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-800/60">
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
