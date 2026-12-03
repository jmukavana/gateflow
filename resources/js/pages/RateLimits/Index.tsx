import { Head } from '@inertiajs/react';

interface Rule {
    id: number;
    algorithm: string;
    max_requests: number;
    window_seconds: number;
    priority: number;
}

export default function RateLimitsIndex({ rules }: { rules: Rule[] }) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title="Rate Limits — GateFlow" />
            <div className="mx-auto max-w-5xl space-y-4">
                <h1 className="text-2xl font-semibold">Rate Limit Rules ({rules.length})</h1>
            </div>
        </div>
    );
}
