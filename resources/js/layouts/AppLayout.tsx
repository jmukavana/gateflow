import { Form, Link, usePage } from '@inertiajs/react';
import {
    Activity,
    Bell,
    Building2,
    FolderKanban,
    Gauge,
    KeyRound,
    LayoutDashboard,
    LogOut,
    Moon,
    PieChart,
    Settings,
    ShieldCheck,
    Sun,
    Users,
    Webhook,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';

interface SharedProps {
    auth?: { user?: { id: number; name: string; email: string } };
    currentOrganization?: { id: number; name: string; slug: string };
    currentRole?: string;
    [key: string]: unknown;
}

export default function AppLayout({ children }: { children: ReactNode }) {
    const { props, url } = usePage<SharedProps>();
    const [dark, setDark] = useState(true);

    useEffect(() => {
        document.documentElement.classList.toggle('dark', dark);
    }, [dark]);

    const orgId = props.currentOrganization?.id;
    const navItems = [
        { label: 'Overview', href: '/dashboard', icon: LayoutDashboard },
        { label: 'Organizations', href: '/organizations', icon: Building2 },
        { label: 'Projects', href: '/projects', icon: FolderKanban },
        { label: 'API Keys', href: '/api-keys', icon: KeyRound },
        { label: 'Rate Limits', href: '/rate-limits', icon: ShieldCheck },
        { label: 'Usage Analytics', href: '/analytics', icon: Activity },
        { label: 'Quotas', href: '/quotas', icon: Gauge },
        { label: 'Webhooks', href: '/webhooks', icon: Webhook },
        { label: 'Notifications', href: '/notifications', icon: Bell },
        ...(orgId ? [{ label: 'Team Members', href: `/organizations/${orgId}/members`, icon: Users }] : []),
        { label: 'Settings', href: '/settings', icon: Settings },
    ];

    return (
        <div className={dark ? 'min-h-screen bg-slate-950 text-slate-100 flex' : 'min-h-screen bg-slate-50 text-slate-900 flex'}>
            <aside
                className={
                    dark
                        ? 'w-64 shrink-0 border-r border-slate-800 bg-slate-900/60 flex flex-col justify-between p-4'
                        : 'w-64 shrink-0 border-r border-slate-200 bg-white flex flex-col justify-between p-4'
                }
            >
                <div className="space-y-6">
                    <div className="flex items-center justify-between px-2">
                        <Link href="/dashboard" className="flex items-center gap-2 font-semibold tracking-tight text-lg">
                            <PieChart className="h-5 w-5 text-indigo-500" />
                            <span>GateFlow</span>
                        </Link>
                        <button
                            type="button"
                            onClick={() => setDark((d) => !d)}
                            aria-label="Toggle theme"
                            className="rounded-lg p-1.5 text-slate-400 hover:bg-slate-800/50"
                        >
                            {dark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
                        </button>
                    </div>

                    {props.currentOrganization && (
                        <div className={dark ? 'rounded-lg border border-slate-800 bg-slate-950/70 px-3 py-2' : 'rounded-lg border border-slate-200 bg-slate-50 px-3 py-2'}>
                            <p className="text-[11px] uppercase tracking-wider text-slate-400">Workspace</p>
                            <p className="truncate text-sm font-medium">{props.currentOrganization.name}</p>
                            {props.currentRole && <p className="text-xs capitalize text-indigo-400">{props.currentRole}</p>}
                        </div>
                    )}

                    <nav className="space-y-1">
                        {navItems.map((item) => {
                            const Icon = item.icon;
                            const active = url.startsWith(item.href);
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    className={`flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition ${
                                        active
                                            ? 'bg-indigo-600 text-white'
                                            : dark
                                              ? 'text-slate-300 hover:bg-slate-800/70'
                                              : 'text-slate-700 hover:bg-slate-100'
                                    }`}
                                >
                                    <Icon className="h-4 w-4 shrink-0" />
                                    <span>{item.label}</span>
                                </Link>
                            );
                        })}
                    </nav>
                </div>

                <div className="border-t border-slate-800/60 pt-4 flex items-center justify-between px-2">
                    <div className="truncate">
                        <p className="truncate text-xs font-medium">{props.auth?.user?.name}</p>
                        <p className="truncate text-[11px] text-slate-400">{props.auth?.user?.email}</p>
                    </div>
                    <Form action="/logout" method="post">
                        {() => (
                            <button type="submit" title="Sign out" className="rounded-lg p-1.5 text-slate-400 hover:text-rose-400">
                                <LogOut className="h-4 w-4" />
                            </button>
                        )}
                    </Form>
                </div>
            </aside>

            <main className="flex-1 overflow-y-auto p-8">{children}</main>
        </div>
    );
}
