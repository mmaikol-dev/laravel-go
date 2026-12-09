import { Head, router } from '@inertiajs/react';
import { useConnectionStatus } from '@laravel/echo-react';
import { useEffect, useMemo, useRef, useState } from 'react';

interface Order {
    id: number;
    order_no: string;
    client_name: string | null;
    product_name: string | null;
    amount: string | null;
    quantity: number | null;
    status: string | null;
    agent: string | null;
    country: string | null;
    city: string | null;
    merchant: string;
    sheet_name: string;
    order_type: string | null;
    created_at: string | null;
    updated_at: string | null;
    edited_at: string | null;
}

interface Board {
    orders: Order[];
    total: number;
    fetched_at: string;
}

interface Props {
    board: Board;
}

const numberFormat = new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
});

function statusClasses(status: string | null): string {
    switch ((status ?? '').toLowerCase()) {
        case 'scheduled':
            return 'bg-sky-50 text-sky-700 ring-sky-200 dark:bg-sky-500/10 dark:text-sky-300 dark:ring-sky-500/20';
        case 'pending':
            return 'bg-amber-50 text-amber-700 ring-amber-200 dark:bg-amber-500/10 dark:text-amber-300 dark:ring-amber-500/20';
        case 'delivered':
        case 'completed':
        case 'confirmed':
            return 'bg-emerald-50 text-emerald-700 ring-emerald-200 dark:bg-emerald-500/10 dark:text-emerald-300 dark:ring-emerald-500/20';
        case 'cancelled':
        case 'canceled':
        case 'rejected':
            return 'bg-rose-50 text-rose-700 ring-rose-200 dark:bg-rose-500/10 dark:text-rose-300 dark:ring-rose-500/20';
        default:
            return 'bg-zinc-100 text-zinc-600 ring-zinc-200 dark:bg-zinc-500/10 dark:text-zinc-300 dark:ring-zinc-500/20';
    }
}

function statusLabel(status: string | null): string {
    return status?.trim() ? status : 'New Orders';
}

function formatAmount(amount: string | null): string {
    if (amount === null) {
        return '—';
    }

    const value = Number(amount);

    return Number.isFinite(value) ? numberFormat.format(value) : amount;
}

function formatTime(value: string | null): string {
    if (!value) {
        return '—';
    }

    const date = new Date(value);

    if (Number.isNaN(date.getTime())) {
        return value;
    }

    return date.toLocaleString('en-GB', {
        day: '2-digit',
        month: 'short',
        hour: '2-digit',
        minute: '2-digit',
    });
}

function lastChange(order: Order): string | null {
    return order.edited_at ?? order.updated_at ?? order.created_at;
}

export default function Index({ board }: Props) {
    const connection = useConnectionStatus();
    const [search, setSearch] = useState('');
    const [newIds, setNewIds] = useState<Set<number>>(new Set());
    const previousIds = useRef<Set<number>>(new Set());
    const previousFetchedAt = useRef<string | null>(null);
    const [flash, setFlash] = useState(false);

    useEffect(() => {
        if (previousFetchedAt.current === null) {
            previousIds.current = new Set(board.orders.map((order) => order.id));
            previousFetchedAt.current = board.fetched_at;
            return;
        }

        if (previousFetchedAt.current === board.fetched_at) {
            return;
        }

        previousFetchedAt.current = board.fetched_at;

        const current = new Set(board.orders.map((order) => order.id));
        const added = board.orders.map((order) => order.id).filter((id) => !previousIds.current.has(id));
        previousIds.current = current;

        setFlash(true);
        window.setTimeout(() => setFlash(false), 1200);

        if (added.length === 0) {
            return;
        }

        setNewIds((existing) => new Set([...existing, ...added]));
        window.setTimeout(() => {
            setNewIds((existing) => {
                const next = new Set(existing);
                added.forEach((id) => next.delete(id));
                return next;
            });
        }, 5000);
    }, [board.fetched_at, board.orders]);

    const filtered = useMemo(() => {
        const term = search.trim().toLowerCase();

        if (term === '') {
            return board.orders;
        }

        return board.orders.filter((order) =>
            [order.order_no, order.client_name, order.product_name, order.agent, order.city, order.country, order.status]
                .filter(Boolean)
                .some((value) => value!.toLowerCase().includes(term)),
        );
    }, [board.orders, search]);

    const inFlight = board.orders.filter((order) => {
        const status = (order.status ?? '').toLowerCase();
        return status === '' || status === 'new orders' || status === 'pending';
    }).length;

    return (
        <>
            <Head title="Sheet Orders" />

            <div className="min-h-screen bg-zinc-50 font-sans text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100">
                <header className="border-b border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
                    <div className="mx-auto flex max-w-[1400px] flex-wrap items-center justify-between gap-4 px-6 py-5">
                        <div>
                            <p className="font-mono text-[11px] tracking-[0.14em] text-zinc-500 uppercase dark:text-zinc-400">
                                realdea1_realdeal · sheet_orders
                            </p>
                            <h1 className="mt-1 text-xl font-semibold tracking-tight">Sheet Orders</h1>
                        </div>

                        <div className="flex items-center gap-3">
                            <div
                                className={`inline-flex items-center gap-2 rounded-full border px-3 py-1.5 text-xs font-medium transition-colors ${
                                    connection === 'connected'
                                        ? 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-500/20 dark:bg-emerald-500/10 dark:text-emerald-300'
                                        : 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-500/20 dark:bg-amber-500/10 dark:text-amber-300'
                                }`}
                            >
                                <span
                                    className={`size-1.5 rounded-full ${
                                        connection === 'connected'
                                            ? `bg-emerald-500 ${flash ? 'animate-ping' : ''}`
                                            : 'bg-amber-500'
                                    }`}
                                />
                                {connection === 'connected' ? 'Live' : `Reverb ${connection}`}
                            </div>

                            <button
                                type="button"
                                onClick={() => router.reload({ only: ['board'] })}
                                className="rounded-md border border-zinc-300 bg-white px-3 py-1.5 text-xs font-medium text-zinc-700 transition-colors hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-200 dark:hover:bg-zinc-800"
                            >
                                Refresh
                            </button>
                        </div>
                    </div>
                </header>

                <main className="mx-auto max-w-[1400px] px-6 py-6">
                    <section className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                        <Stat label="Orders in database" value={board.total.toLocaleString('en-US')} />
                        <Stat label="Loaded on this board" value={board.orders.length.toString()} />
                        <Stat label="Awaiting action" value={inFlight.toString()} />
                        <Stat label="Last sync" value={formatTime(board.fetched_at)} mono />
                    </section>

                    <section className="mt-6 overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-sm dark:border-zinc-800 dark:bg-zinc-900">
                        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-zinc-200 px-4 py-3 dark:border-zinc-800">
                            <div className="flex items-center gap-2">
                                <h2 className="text-sm font-medium">Recently changed orders</h2>
                                <span className="rounded-full bg-zinc-100 px-2 py-0.5 font-mono text-[11px] text-zinc-500 dark:bg-zinc-800 dark:text-zinc-400">
                                    recent first
                                </span>
                            </div>

                            <input
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                                placeholder="Filter by order, customer, product, agent, city..."
                                className="h-9 w-full max-w-sm rounded-md border border-zinc-300 bg-white px-3 text-sm outline-none placeholder:text-zinc-400 focus:border-zinc-900 focus:ring-2 focus:ring-zinc-900/10 dark:border-zinc-700 dark:bg-zinc-950 dark:focus:border-zinc-300 dark:focus:ring-zinc-300/10"
                            />
                        </div>

                        <div className="overflow-x-auto">
                            <table className="w-full border-collapse text-left text-sm">
                                <thead>
                                    <tr className="border-b border-zinc-200 text-[11px] tracking-[0.08em] text-zinc-500 uppercase dark:border-zinc-800 dark:text-zinc-400">
                                        <th className="px-4 py-2.5 font-medium">Order</th>
                                        <th className="px-4 py-2.5 font-medium">Customer</th>
                                        <th className="px-4 py-2.5 font-medium">Product</th>
                                        <th className="px-4 py-2.5 text-right font-medium">Amount</th>
                                        <th className="px-4 py-2.5 font-medium">Status</th>
                                        <th className="px-4 py-2.5 font-medium">Agent</th>
                                        <th className="px-4 py-2.5 font-medium">Last change</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {filtered.map((order) => (
                                        <tr
                                            key={order.id}
                                            className={`border-b border-zinc-100 last:border-0 dark:border-zinc-800/70 ${
                                                newIds.has(order.id)
                                                    ? 'bg-emerald-50/70 dark:bg-emerald-500/5'
                                                    : 'hover:bg-zinc-50 dark:hover:bg-zinc-800/40'
                                            }`}
                                        >
                                            <td className="px-4 py-2.5 whitespace-nowrap">
                                                <div className="font-mono text-[13px] font-medium">{order.order_no}</div>
                                                <div className="font-mono text-[11px] text-zinc-400">#{order.id}</div>
                                            </td>
                                            <td className="px-4 py-2.5">
                                                <div className="max-w-[200px] truncate font-medium">{order.client_name ?? '—'}</div>
                                                <div className="text-[11px] text-zinc-500 dark:text-zinc-400">
                                                    {[order.city, order.country].filter(Boolean).join(', ') || '—'}
                                                </div>
                                            </td>
                                            <td className="px-4 py-2.5">
                                                <div className="max-w-[180px] truncate">{order.product_name ?? '—'}</div>
                                                <div className="text-[11px] text-zinc-500 dark:text-zinc-400">
                                                    {order.quantity ? `${order.quantity} units` : '—'}
                                                </div>
                                            </td>
                                            <td className="px-4 py-2.5 text-right font-mono text-[13px]">
                                                {formatAmount(order.amount)}
                                            </td>
                                            <td className="px-4 py-2.5">
                                                <span
                                                    className={`inline-flex rounded-full px-2 py-0.5 text-[11px] font-medium ring-1 ring-inset ${statusClasses(order.status)}`}
                                                >
                                                    {statusLabel(order.status)}
                                                </span>
                                            </td>
                                            <td className="px-4 py-2.5 whitespace-nowrap text-zinc-600 dark:text-zinc-300">
                                                {order.agent ?? '—'}
                                            </td>
                                            <td className="px-4 py-2.5 whitespace-nowrap font-mono text-[11px] text-zinc-500 dark:text-zinc-400">
                                                {formatTime(lastChange(order))}
                                            </td>
                                        </tr>
                                    ))}

                                    {filtered.length === 0 && (
                                        <tr>
                                            <td colSpan={7} className="px-4 py-16 text-center text-zinc-500 dark:text-zinc-400">
                                                No orders match “{search}”.
                                            </td>
                                        </tr>
                                    )}
                                </tbody>
                            </table>
                        </div>

                        <div className="flex items-center justify-between border-t border-zinc-200 px-4 py-3 text-xs text-zinc-500 dark:border-zinc-800 dark:text-zinc-400">
                            <span>
                                Showing {filtered.length} of {board.orders.length} loaded orders
                            </span>
                            <span className="font-mono">updated {formatTime(board.fetched_at)}</span>
                        </div>
                    </section>
                </main>
            </div>
        </>
    );
}

function Stat({ label, value, mono = false }: { label: string; value: string; mono?: boolean }) {
    return (
        <div className="rounded-lg border border-zinc-200 bg-white px-4 py-3 dark:border-zinc-800 dark:bg-zinc-900">
            <p className="text-[11px] font-medium tracking-[0.08em] text-zinc-500 uppercase dark:text-zinc-400">{label}</p>
            <p className={`mt-1 text-lg font-semibold tracking-tight ${mono ? 'font-mono text-base' : ''}`}>{value}</p>
        </div>
    );
}
