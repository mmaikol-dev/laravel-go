<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).

## Sheet Orders

The app uses session authentication against the existing `users` table.
Guests are sent to `/login`; signed-in users land on `/sheetorders`.

`/sheetorders` provides the authenticated Sheet Orders list, filters, order
history, create, and inline edit. `g.o.d` users can delete orders; merchants
are scoped to their own orders, and other roles are scoped to their country.
It reads and writes the existing `sheet_orders` and `order_histories` tables in
the shared MySQL database.

Automatic product matching, inventory deductions, and customer WhatsApp
messaging are outside this Sheet Orders page port and remain to be integrated
separately.

## UI previews

When `APP_ENV=local`, the sidebar exposes the imported source pages, including
the dashboard at `/dashboard`. The dashboard, order views, catalog, scans,
finance, warehouse, and statistics previews fetch read-only data from the
shared database. Preview routes do not implement page mutations, integrations,
or external API calls; those features remain deferred.

`GET /orders` remains a separate, read-only view of the 100 most recently
changed orders. The `orders:watch` command polls the shared table every 2
seconds and broadcasts an `OrderBoardChanged` event on the public `orders`
channel when it detects a new row or edit. Both order pages use live Inertia
props to refresh when that event is broadcast.

Run everything:

```bash
npm run dev
```

(server + Vite + Reverb + the `orders:watch` poller)

