import '../css/app.css';

import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';
import { Toaster as SileoToaster } from 'sileo';
import { createRoot } from 'react-dom/client';

import { initializeTheme } from './hooks/use-appearance';
import { route } from './lib/route';

const appName = 'RealDeal';

Object.assign(globalThis, { route });

configureEcho({
    broadcaster: 'reverb',
    namespace: false,
});

void createInertiaApp({
    title: (title) => (title ? `${title} - ${appName}` : appName),
    progress: {
        color: 'var(--primary)',
    },
    live: echo(),
    setup({ el, App, props }) {
        if (!el) {
            return;
        }

        const root = createRoot(el);
        root.render(
            <>
                <App {...props} />
                <SileoToaster position="top-center" theme="system" options={{ fill: 'var(--primary)' }} />
            </>,
        );
    },
});

initializeTheme();
