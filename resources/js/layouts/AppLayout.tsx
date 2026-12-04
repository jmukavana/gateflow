import { Form, Link, router, usePage } from '@inertiajs/react';
import {
    Activity,
    Bell,
    BookOpen,
    Building2,
    CheckCircle2,
    FolderKanban,
    Gauge,
    KeyRound,
    LayoutDashboard,
    LogOut,
    Menu,
    PieChart,
    Settings,
    ShieldCheck,
    Users,
    Webhook,
    X,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';
import ThemeToggle from '../components/ThemeToggle';

interface OrgSummary {
    id: number;
    name: string;
    slug: string;
}

interface SharedProps {
    auth?: { user?: { id: number; name: string; email: string } };
    currentOrganization?: OrgSummary;
    currentRole?: string;
    userOrganizations?: OrgSummary[];
    flash?: Record<string, unknown>;
    [key: string]: unknown;
}

export default function AppLayout({ children }: { children: ReactNode }) {
    const { props, url } = usePage<SharedProps>();
    const [sidebarOpen, setSidebarOpen] = useState(false);
    const [toastVisible, setToastVisible] = useState(false);

    const toastMessage = typeof props.flash?.toast === 'string' ? props.flash.toast : null;

    useEffect(() => {
        if (!toastMessage) return;
        setToastVisible(true);
        const timer = setTimeout(() => setToastVisible(false), 4000);
        return () => clearTimeout(timer);
    }, [toastMessage]);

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
        { label: 'Documentation', href: '/docs', icon: BookOpen },
        { label: 'Settings', href: '/settings', icon: Settings },
    ];

    const handleSwitchOrg = (newOrgId: string) => {
        if (!newOrgId) return;
        router.post(`/organizations/${newOrgId}/switch`);
    };

    return (
        <div className="min-h-screen bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100 flex transition-colors duration-150">
            <aside
                className={`${sidebarOpen ? 'fixed inset-y-0 left-0 z-40 flex' : 'hidden md:flex'} w-64 shrink-0 flex-col justify-between border-r border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-900`}
            >
                <div className="space-y-5">
                    <div className="flex items-center justify-between px-1">
                        <Link href="/dashboard" className="flex items-center gap-2 font-semibold tracking-tight text-lg text-slate-900 dark:text-slate-100">
                            <PieChart className="h-5 w-5 text-indigo-600 dark:text-indigo-400" />
                            <span>GateFlow</span>
                        </Link>
                        <div className="flex items-center gap-1">
                            <ThemeToggle />
                            <button
                                type="button"
                                onClick={() => setSidebarOpen(false)}
                                aria-label="Close sidebar"
                                className="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800 md:hidden"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>
                    </div>

                    {props.userOrganizations && props.userOrganizations.length > 0 && (
                        <div className="rounded-lg border border-slate-200 bg-slate-50 p-2.5 dark:border-slate-800 dark:bg-slate-950/70">
                            <label htmlFor="workspace-switch" className="block text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                                Workspace {props.currentRole ? `· ${props.currentRole}` : ''}
                            </label>
                            <select
                                id="workspace-switch"
                                value={props.currentOrganization?.id ?? ''}
                                onChange={(e) => handleSwitchOrg(e.target.value)}
                                className="mt-1 w-full rounded-md border border-slate-300 bg-white px-2 py-1 text-xs font-medium text-slate-900 focus:border-indigo-500 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                            >
                                {props.userOrganizations.map((org) => (
                                    <option key={org.id} value={org.id}>
                                        {org.name}
                                    </option>
                                ))}
                            </select>
                        </div>
                    )}

                    <nav className="space-y-1">
                        {navItems.map((item) => {
                            const Icon = item.icon;
                            const active = url === item.href || url.startsWith(item.href + '/');
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    onClick={() => setSidebarOpen(false)}
                                    className={`flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition ${
                                        active
                                            ? 'bg-indigo-600 text-white shadow-xs'
                                            : 'text-slate-700 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800/70'
                                    }`}
                                >
                                    <Icon className="h-4 w-4 shrink-0" />
                                    <span>{item.label}</span>
                                </Link>
                            );
                        })}
                    </nav>
                </div>

                <div className="border-t border-slate-200 dark:border-slate-800 pt-4 flex items-center justify-between px-1">
                    <div className="truncate">
                        <p className="truncate text-xs font-medium text-slate-900 dark:text-slate-100">{props.auth?.user?.name}</p>
                        <p className="truncate text-[11px] text-slate-500 dark:text-slate-400">{props.auth?.user?.email}</p>
                    </div>
                    <Form action="/logout" method="post">
                        {() => (
                            <button
                                type="submit"
                                title="Sign out"
                                className="rounded-lg p-1.5 text-slate-500 hover:bg-rose-50 hover:text-rose-600 dark:text-slate-400 dark:hover:bg-rose-500/10 dark:hover:text-rose-400"
                            >
                                <LogOut className="h-4 w-4" />
                            </button>
                        )}
                    </Form>
                </div>
            </aside>

            <div className="flex-1 flex flex-col min-w-0">
                <header className="md:hidden flex items-center justify-between border-b border-slate-200 bg-white px-4 py-3 dark:border-slate-800 dark:bg-slate-900">
                    <button type="button" onClick={() => setSidebarOpen(true)} aria-label="Open menu" className="text-slate-700 dark:text-slate-200">
                        <Menu className="h-5 w-5" />
                    </button>
                    <span className="font-semibold">GateFlow</span>
                    <ThemeToggle />
                </header>

                {toastVisible && toastMessage && (
                    <div className="fixed bottom-5 right-5 z-50 flex items-center gap-2 rounded-lg border border-emerald-300 bg-white px-4 py-3 text-sm text-emerald-700 shadow-xl dark:border-emerald-500/40 dark:bg-slate-900 dark:text-emerald-300">
                        <CheckCircle2 className="h-4 w-4 shrink-0" />
                        <span>{toastMessage}</span>
                    </div>
                )}

                <main className="flex-1 overflow-y-auto p-6 lg:p-8">{children}</main>
            </div>
        </div>
    );
}
