import { Head, Link } from '@inertiajs/react';

interface ErrorProps {
    status: number;
    message?: string;
}

export default function ErrorPage({ status, message }: ErrorProps) {
    return (
        <div className="min-h-screen flex items-center justify-center bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100 px-4">
            <Head title={`Error ${status} — GateFlow`} />
            <div className="text-center space-y-3">
                <p className="text-5xl font-semibold text-indigo-600 dark:text-indigo-400">{status}</p>
                <p className="text-sm text-slate-600 dark:text-slate-400">{message || 'Something went wrong.'}</p>
                <Link
                    href="/dashboard"
                    className="inline-block rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500"
                >
                    Back to Dashboard
                </Link>
            </div>
        </div>
    );
}
