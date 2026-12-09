declare global {
    var route: (name: string, params?: unknown, absolute?: boolean) => string;
}

export {};
