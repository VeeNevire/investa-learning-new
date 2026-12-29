<?php

namespace App\Http\Controllers\Admin;

use App\Exceptions\InvestaApiUnavailable;
use Closure;
use Illuminate\Http\Client\RequestException;
use Illuminate\Http\RedirectResponse;

trait SavesChanges
{
    /**
     * Runs a change. Returns null when it is saved. Otherwise returns to the
     * page with a message under `$field`, so what the admin typed is kept.
     */
    private function save(string $field, Closure $change, ?string $conflict = null): ?RedirectResponse
    {
        try {
            $change();
        } catch (InvestaApiUnavailable $exception) {
            $cause = $exception->getPrevious();
            $refused = $conflict !== null && $cause instanceof RequestException && $cause->response->status() === 409;

            return back()->withErrors([
                $field => $refused ? $conflict : 'Gagal menyimpan. Coba lagi beberapa saat lagi.',
            ]);
        }

        return null;
    }
}
