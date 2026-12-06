import { useState } from 'react';

export default function ThemeToggle() {
    const [dark, setDark] = useState(() => document.documentElement.classList.contains('dark'));

    function toggle() {
        const next = !dark;
        document.documentElement.classList.toggle('dark', next);
        localStorage.theme = next ? 'dark' : 'light';
        setDark(next);
    }

    return (
        <button
            type="button"
            onClick={toggle}
            className="btn border-0 bg-transparent px-2 dark:bg-transparent"
            title="Toggle theme"
        >
            {dark ? '☀' : '☾'}
        </button>
    );
}
