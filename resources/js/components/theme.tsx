import { useCallback, useEffect, useState } from 'react';

type Theme = 'dark' | 'light';

function apply(theme: Theme) {
    document.documentElement.classList.toggle('dark', theme === 'dark');
    localStorage.setItem('fleet-theme', theme);
}

export function useTheme() {
    const [theme, setTheme] = useState<Theme>(() => {
        const saved = localStorage.getItem('fleet-theme');
        return saved === 'light' ? 'light' : 'dark';
    });

    useEffect(() => {
        apply(theme);
    }, [theme]);

    const toggle = useCallback(() => {
        setTheme((current) => (current === 'dark' ? 'light' : 'dark'));
    }, []);

    return { theme, toggle };
}
