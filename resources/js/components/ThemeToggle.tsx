import { Monitor, Moon, Sun } from 'lucide-react';
import { useTheme, type ThemeMode } from '../hooks/useTheme';

const modes: { value: ThemeMode; label: string; icon: typeof Sun }[] = [
    { value: 'light', label: 'Light mode', icon: Sun },
    { value: 'system', label: 'System theme', icon: Monitor },
    { value: 'dark', label: 'Dark mode', icon: Moon },
];

export default function ThemeToggle() {
    const { mode, setMode } = useTheme();

    return (
        <div
            role="group"
            aria-label="Theme selection"
            className="inline-flex items-center rounded-lg border border-slate-200 bg-slate-100 p-0.5 dark:border-slate-800 dark:bg-slate-950"
        >
            {modes.map((m) => {
                const Icon = m.icon;
                const active = mode === m.value;
                return (
                    <button
                        key={m.value}
                        type="button"
                        title={m.label}
                        aria-label={m.label}
                        aria-pressed={active}
                        onClick={() => setMode(m.value)}
                        className={`rounded-md p-1.5 transition ${
                            active
                                ? 'bg-white text-indigo-600 shadow-xs dark:bg-slate-800 dark:text-indigo-400'
                                : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                        }`}
                    >
                        <Icon className="h-3.5 w-3.5" />
                    </button>
                );
            })}
        </div>
    );
}
