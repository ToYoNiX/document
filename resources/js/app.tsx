import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} · Document` : 'Document'),
    layout: (name) => (name.startsWith('Auth/') || name === 'Error' ? null : AppLayout),
    progress: {
        color: '#4f46e5',
    },
});
