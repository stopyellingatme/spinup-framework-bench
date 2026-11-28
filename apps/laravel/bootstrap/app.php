<?php

use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Route;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        commands: __DIR__.'/../routes/console.php',
        health: '/up',
        // The benchmark health route is outside the web group: it starts no session,
        // so it sets no cookie and makes no database call. The global middleware stays.
        then: function () {
            Route::get('/healthz', fn () => response('ok', 200, ['Content-Type' => 'text/plain']));
        },
    )
    ->withMiddleware(function (Middleware $middleware): void {
        // The load tool sends JSON with no CSRF token. The token check stays on for all other routes.
        $middleware->preventRequestForgery(except: ['api/auth/*']);
        // The app has no sign-in page. A guest gets the 401 JSON answer, not a redirect.
        $middleware->redirectGuestsTo(fn (Request $request) => null);
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        $exceptions->shouldRenderJsonWhen(
            fn (Request $request) => $request->is('api/*') || $request->expectsJson(),
        );
    })->create();
