import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    serverHead: true,
    title: (title) => (title ? `${title} · Document` : 'Document'),
    progress: {
        color: '#4f46e5',
    },
});
