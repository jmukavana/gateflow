import { Head } from '@inertiajs/react';

export default function AnalyticsIndex({ summary }: { summary: { total_requests: number } }) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title="Usage Analytics — GateFlow" />
            <div className="mx-auto max-w-5xl">
                <h1 className="text-2xl font-semibold">Usage Analytics ({summary.total_requests} requests)</h1>
            </div>
        </div>
    );
}
