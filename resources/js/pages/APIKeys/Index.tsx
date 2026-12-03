import { Head } from '@inertiajs/react';

interface APIKey {
    id: number;
    name: string;
    prefix: string;
    environment: string;
}

export default function APIKeysIndex({ apiKeys }: { apiKeys: APIKey[] }) {
    return (
        <div className="min-h-screen bg-slate-950 text-slate-100 p-8">
            <Head title="API Keys — GateFlow" />
            <div className="mx-auto max-w-5xl space-y-4">
                <h1 className="text-2xl font-semibold">API Keys ({apiKeys.length})</h1>
                <div className="rounded-xl border border-slate-800 bg-slate-900 divide-y divide-slate-800">
                    {apiKeys.map((k) => (
                        <div key={k.id} className="flex items-center justify-between p-4">
                            <span className="font-medium">{k.name}</span>
                            <code className="text-xs text-slate-400">{k.prefix}_••••••••</code>
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}
