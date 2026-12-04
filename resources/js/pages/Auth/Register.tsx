import { Form, Head, Link } from '@inertiajs/react';
import { PieChart } from 'lucide-react';
import ThemeToggle from '../../components/ThemeToggle';

export default function Register() {
    return (
        <div className="min-h-screen flex items-center justify-center bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100 px-4 transition-colors duration-150">
            <Head title="Register — GateFlow" />
            <div className="fixed top-4 right-4">
                <ThemeToggle />
            </div>
            <div className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm dark:border-slate-800 dark:bg-slate-900 dark:shadow-xl">
                <div className="flex items-center gap-2 text-indigo-600 dark:text-indigo-400 mb-3">
                    <PieChart className="h-5 w-5" />
                    <span className="font-semibold tracking-tight">GateFlow</span>
                </div>
                <h1 className="text-2xl font-semibold tracking-tight">Create your GateFlow account</h1>
                <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">Provision an organization and start managing APIs</p>
                <Form action="/register" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="block text-sm font-medium text-slate-700 dark:text-slate-300" htmlFor="name">
                                    Full Name
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    type="text"
                                    required
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                />
                                {errors.name && <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.name}</p>}
                            </div>
                            <div>
                                <label className="block text-sm font-medium text-slate-700 dark:text-slate-300" htmlFor="email">
                                    Email
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    required
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                />
                                {errors.email && <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.email}</p>}
                            </div>
                            <div>
                                <label className="block text-sm font-medium text-slate-700 dark:text-slate-300" htmlFor="organization_name">
                                    Organization Name
                                </label>
                                <input
                                    id="organization_name"
                                    name="organization_name"
                                    type="text"
                                    placeholder="Acme Corp"
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                />
                                {errors.organization_name && (
                                    <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.organization_name}</p>
                                )}
                            </div>
                            <div>
                                <label className="block text-sm font-medium text-slate-700 dark:text-slate-300" htmlFor="password">
                                    Password
                                </label>
                                <input
                                    id="password"
                                    name="password"
                                    type="password"
                                    required
                                    className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
                                />
                                {errors.password && <p className="mt-1 text-xs text-rose-600 dark:text-rose-400">{errors.password}</p>}
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                            >
                                {processing ? 'Creating account...' : 'Create account'}
                            </button>
                        </>
                    )}
                </Form>
                <p className="mt-4 text-center text-sm text-slate-500 dark:text-slate-400">
                    Already registered?{' '}
                    <Link href="/login" className="text-indigo-600 hover:text-indigo-500 dark:text-indigo-400 dark:hover:text-indigo-300">
                        Sign in
                    </Link>
                </p>
            </div>
        </div>
    );
}
