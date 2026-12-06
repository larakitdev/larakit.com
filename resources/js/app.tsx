import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { larakit } from '@larakit/react';

// The panel's own components, which its screens name with Component("..."): Vite finds them from here.
larakit({ components: import.meta.glob('./larakit/components/**/*.tsx') });

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#1dbf78',
    },
});
