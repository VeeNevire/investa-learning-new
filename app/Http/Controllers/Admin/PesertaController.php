<?php

namespace App\Http\Controllers\Admin;

use App\Services\InvestaApi;
use App\Services\InvestaDirectory;
use App\Services\InvestaLookups;
use App\Support\AdminTable;
use App\Support\ApiFormat;
use App\Support\Xlsx;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Validation\Rule;
use Inertia\Inertia;
use Inertia\Response;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

class PesertaController
{
    use SavesChanges;

    public function index(Request $request, InvestaDirectory $directory, InvestaLookups $lookups): Response
    {
        return Inertia::render('admin/peserta/data-peserta', [
            'table' => $this->table($request, $directory),
            'examOptions' => InvestaLookups::options($lookups->examTypes()),
            'classOptions' => InvestaLookups::options($lookups->classes()),
        ]);
    }

    /**
     * The rows of the list with its current search, filters and order.
     */
    public function download(Request $request, InvestaDirectory $directory): BinaryFileResponse
    {
        $rows = [];

        foreach ($this->table($request, $directory, PHP_INT_MAX)['rows'] as $row) {
            $rows[] = [
                count($rows) + 1,
                $row['uid'],
                $row['userId'],
                $row['name'],
                $row['institution'],
                $row['class'],
                $row['exam'],
                $row['registered'],
                $row['status'] === 'aktif' ? 'Aktif' : 'Nonaktif',
            ];
        }

        return Xlsx::download(
            'peserta-'.now()->format('Y-m-d').'.xlsx',
            ['No', 'UID', 'User ID', 'Nama', 'Institusi', 'Kelas', 'Jenis Ujian', 'Tgl. Registrasi', 'Status'],
            $rows,
        );
    }

    public function update(string $uid, Request $request, InvestaApi $api, InvestaDirectory $directory, InvestaLookups $lookups): RedirectResponse
    {
        $data = $request->validate([
            'name' => ['required', 'string', 'max:50'],
            'institution' => ['nullable', 'string', 'max:50'],
            'examId' => ['required', Rule::in(array_keys($lookups->examTypes()))],
            'classId' => ['required', Rule::in(array_keys($lookups->classes()))],
        ]);

        return $this->save('name', function () use ($api, $directory, $uid, $data) {
            // Columns that are not sent keep their value.
            $api->write('admin/peserta/UpdatePeserta', [
                'uid' => $uid,
                'nama' => $data['name'],
                'institusi' => (string) ($data['institution'] ?? ''),
                'jenis_ujian' => $data['examId'],
                'kelas' => $data['classId'],
            ]);
            $directory->forgetParticipants();
        }) ?? back();
    }

    public function status(string $uid, Request $request, InvestaApi $api, InvestaDirectory $directory): RedirectResponse
    {
        $request->validate(['active' => ['required', 'boolean']]);
        $status = $request->boolean('active') ? 'YES' : 'NO';

        return $this->save('active', function () use ($api, $directory, $status, $uid) {
            $api->writeViaGet("admin/peserta/UpdateStatus/{$status}/{$uid}");
            $directory->forgetParticipants();
        }) ?? back();
    }

    /**
     * Login sessions of one participant. The stored end time is a 12-hour
     * clock without AM/PM, so only the start and the duration are shown.
     */
    public function log(string $uid, Request $request, InvestaApi $api, InvestaDirectory $directory): Response
    {
        $participant = $directory->participants()->firstWhere('uid', $uid);
        abort_if($participant === null, 404);

        $response = $api->get("admin/peserta/LogPeserta/{$uid}", ['jam24' => 1]);
        $rows = collect(InvestaApi::rows($response))->map(fn (array $row) => [
            'id' => (int) $row['id'],
            // Older backends do not send `mulai`; their hour is ambiguous.
            'started' => isset($row['mulai']) ? ApiFormat::date($row['mulai'], withTime: true) : ApiFormat::date($row['start_time']),
            'seconds' => $seconds = $row['jam'] === null ? null : $this->seconds($row),
            'duration' => $seconds === null ? null : $this->duration($seconds),
            'ip' => (string) ($row['IP'] ?? ''),
        ]);

        return Inertia::render('admin/peserta/log-peserta', [
            'participant' => ['uid' => $uid, 'name' => $participant['name']],
            'total' => $this->duration($this->seconds($response)),
            'table' => AdminTable::fromCollection($rows, $request, sorts: ['id', 'seconds', 'ip']),
        ]);
    }

    public function cardBackground(InvestaApi $api): Response
    {
        $cards = collect(InvestaApi::rows($api->get('admin/peserta/background')))
            ->map(fn (array $row) => [
                'id' => (int) $row['id'],
                'uid' => (string) $row['uid_peserta'],
                'institution' => (string) $row['instansi'],
                'image' => ApiFormat::asset('image/peserta/background', $row['image']),
            ]);

        return Inertia::render('admin/peserta/card-background', [
            'cards' => $cards->values()->all(),
        ]);
    }

    /**
     * @return array<string, mixed>
     */
    private function table(Request $request, InvestaDirectory $directory, int $perPage = AdminTable::PER_PAGE): array
    {
        return AdminTable::fromCollection(
            $directory->participants(),
            $request,
            search: ['name', 'userId', 'uid', 'institution'],
            filters: ['examId', 'classId', 'status'],
            perPage: $perPage,
            sorts: ['uid', 'userId', 'name', 'institution', 'class', 'exam', 'registeredAt', 'status'],
        );
    }

    /**
     * @param  array<mixed>  $time  `jam`, `menit` and `detik` from the backend
     */
    private function seconds(array $time): int
    {
        return (int) ($time['jam'] ?? 0) * 3600 + (int) ($time['menit'] ?? 0) * 60 + (int) ($time['detik'] ?? 0);
    }

    private function duration(int $seconds): string
    {
        return sprintf('%d jam %d menit %d detik', intdiv($seconds, 3600), intdiv($seconds, 60) % 60, $seconds % 60);
    }
}
