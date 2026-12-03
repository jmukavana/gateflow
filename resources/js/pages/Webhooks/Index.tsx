import { Head } from '@inertiajs/react';

export default function WebhooksIndex({ endpoints }: { endpoints: { id: number; url: string }[] }) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title="Webhooks — GateFlow" />
            <div className="mx-auto max-w-5xl">
                <h1 className="text-2xl font-semibold">Webhooks ({endpoints.length})</h1>
            </div>
        </div>
    );
}
