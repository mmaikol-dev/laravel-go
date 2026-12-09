const namedRoutes: Record<string, string> = {
    home: '/',
    login: '/login',
    logout: '/logout',
    register: '/register',
    'password.request': '/forgot-password',
    'password.email': '/forgot-password',
    'profile.edit': '/settings/profile',
    dashboard: '/dashboard',
    'select-country': '/select-country',
    'sheetorders.index': '/sheetorders',
    'sheetorders.store': '/sheetorders',
};

/**
 * Minimal stand-in for Ziggy's global route() helper. The ported UI calls
 * route('name') for a handful of links; everything else navigates with
 * literal URLs, so a small name map is enough.
 */
export function route(name: string, params?: unknown, absolute = false): string {
    let path = namedRoutes[name] ?? '/';

    if (params && typeof params === 'object' && !Array.isArray(params)) {
        for (const [key, value] of Object.entries(params as Record<string, unknown>)) {
            if (value === undefined || value === null) continue;
            path = path.replace(`:${key}`, encodeURIComponent(String(value)));
        }
    }

    if (typeof params === 'number' || typeof params === 'string') {
        path = `${path.replace(/\/$/, '')}/${encodeURIComponent(String(params))}`;
    }

    return absolute && typeof window !== 'undefined' ? `${window.location.origin}${path}` : path;
}

export default route;
