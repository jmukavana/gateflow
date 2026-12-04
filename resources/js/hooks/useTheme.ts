import { useCallback, useEffect, useState } from 'react';

export type ThemeMode = 'light' | 'dark' | 'system';

const STORAGE_KEY = 'gateflow-theme';

function resolveDark(mode: ThemeMode): boolean {
    if (mode === 'dark') return true;
    if (mode === 'light') return false;
    if (typeof window === 'undefined' || !window.matchMedia) return false;
    return window.matchMedia('(prefers-color-scheme: dark)').matches;
}

function readStoredMode(): ThemeMode {
    if (typeof window === 'undefined') return 'system';
    try {
        const stored = localStorage.getItem(STORAGE_KEY);
        if (stored === 'light' || stored === 'dark' || stored === 'system') {
            return stored;
        }
    } catch {
        // ignore storage errors
    }
    return 'system';
}

export function useTheme() {
    const [mode, setModeState] = useState<ThemeMode>(readStoredMode);
    const [isDark, setIsDark] = useState<boolean>(() => resolveDark(readStoredMode()));

    const applyMode = useCallback((next: ThemeMode) => {
        const dark = resolveDark(next);
        document.documentElement.classList.toggle('dark', dark);
        setIsDark(dark);
    }, []);

    const setMode = useCallback(
        (next: ThemeMode) => {
            setModeState(next);
            try {
                localStorage.setItem(STORAGE_KEY, next);
            } catch {
                // ignore storage errors
            }
            applyMode(next);
        },
        [applyMode],
    );

    useEffect(() => {
        applyMode(mode);
        if (mode !== 'system' || !window.matchMedia) return;
        const mq = window.matchMedia('(prefers-color-scheme: dark)');
        const listener = () => applyMode('system');
        mq.addEventListener('change', listener);
        return () => mq.removeEventListener('change', listener);
    }, [mode, applyMode]);

    return { mode, isDark, setMode };
}
