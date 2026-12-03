import { Form, Head, Link } from '@inertiajs/react';

export default function Login() {
    return (
        <div className="min-h-screen flex items-center justify-center bg-slate-950 text-slate-100 px-4">
            <Head title="Sign In — GateFlow" />
            <div className="w-full max-w-md rounded-xl border border-slate-800 bg-slate-900 p-8 shadow-xl">
                <h1 className="text-2xl font-semibold tracking-tight">Sign in to GateFlow</h1>
                <p className="mt-1 text-sm text-slate-400">Multi-tenant API Gateway &amp; Rate-Limiting Control Plane</p>
                <Form action="/login" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="block text-sm font-medium text-slate-300" htmlFor="email">
                                    Email
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    required
                                    className="mt-1 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100 focus:border-indigo-500 focus:outline-none"
                                />
                                {errors.email && <p className="mt-1 text-xs text-rose-400">{errors.email}</p>}
                            </div>
                            <div>
                                <label className="block text-sm font-medium text-slate-300" htmlFor="password">
                                    Password
                                </label>
                                <input
                                    id="password"
                                    name="password"
                                    type="password"
                                    required
                                    className="mt-1 w-full rounded-lg border border-slate-700 bg-slate-950 px-3 py-2 text-sm text-slate-100 focus:border-indigo-500 focus:outline-none"
                                />
                                {errors.password && <p className="mt-1 text-xs text-rose-400">{errors.password}</p>}
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                            >
                                {processing ? 'Signing in...' : 'Sign in'}
                            </button>
                        </>
                    )}
                </Form>
                <p className="mt-4 text-center text-sm text-slate-400">
                    Need an account?{' '}
                    <Link href="/register" className="text-indigo-400 hover:text-indigo-300">
                        Create one
                    </Link>
                </p>
            </div>
        </div>
    );
}
