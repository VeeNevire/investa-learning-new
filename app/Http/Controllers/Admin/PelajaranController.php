<?php

namespace App\Http\Controllers\Admin;

use App\Services\InvestaApi;
use App\Services\InvestaLookups;
use App\Support\AdminTable;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

class PelajaranController
{
    use SavesChanges;

    private const NAME_RULES = ['name' => ['required', 'string', 'max:100']];

    public function index(Request $request, InvestaApi $api): Response
    {
        $rows = collect(InvestaApi::rows($api->get('admin/data/soal/MateriPelajaran')))
            ->sortByDesc('kd_pelajaran')
            ->map(fn (array $row) => [
                'code' => (string) $row['kd_pelajaran'],
                'name' => (string) $row['nm_pelajaran'],
                'status' => (int) $row['status_pelajaran'] === 1 ? 'aktif' : 'nonaktif',
            ]);

        return Inertia::render('admin/pelajaran/data-pelajaran', [
            'table' => AdminTable::fromCollection(
                $rows,
                $request,
                search: ['name', 'code'],
                filters: ['status'],
                sorts: ['code', 'name', 'status'],
            ),
        ]);
    }

    public function store(Request $request, InvestaApi $api, InvestaLookups $lookups): RedirectResponse
    {
        $name = $request->validate(self::NAME_RULES)['name'];

        return $this->save('name', function () use ($api, $lookups, $name) {
            // Ask again: another admin may have used the code shown on the form.
            $code = (string) ($api->get('admin/pelajaran/lastCode')['number'] ?? '');

            $api->write('admin/pelajaran/StorePelajaran', ['kd_pelajaran' => $code, 'nm_pelajaran' => $name]);
            $lookups->forgetSubjects();
        }) ?? to_route('admin.data-pelajaran');
    }

    public function rename(string $code, Request $request, InvestaApi $api, InvestaLookups $lookups): RedirectResponse
    {
        $name = $request->validate(self::NAME_RULES)['name'];

        return $this->save('name', function () use ($api, $lookups, $code, $name) {
            $api->write('admin/pelajaran/UpdatePelajaran', ['kd_pelajaran' => $code, 'nm_pelajaran' => $name]);
            $lookups->forgetSubjects();
        }) ?? back();
    }

    public function status(string $code, Request $request, InvestaApi $api): RedirectResponse
    {
        $request->validate(['active' => ['required', 'boolean']]);

        return $this->save('active', fn () => $api->write('admin/pelajaran/UpdateStatus', [
            'kd_pelajaran' => $code,
            'status' => $request->boolean('active') ? 1 : 0,
        ])) ?? back();
    }

    public function latihan(Request $request, InvestaApi $api, InvestaLookups $lookups): Response
    {
        return $this->details('admin/pelajaran/detail-latihan', 'soal_latihan', $request, $api, $lookups);
    }

    public function tryout(Request $request, InvestaApi $api, InvestaLookups $lookups): Response
    {
        return $this->details('admin/pelajaran/detail-tryout', 'soal_ujian', $request, $api, $lookups);
    }

    public function videoConference(Request $request, InvestaApi $api): Response
    {
        $rows = collect(InvestaApi::rows($api->get('admin/vidcon/TampilJadwal')))
            ->map(fn (array $row) => [
                'id' => (int) $row['id_vidcon'],
                'title' => (string) $row['title'],
                'participants' => (int) $row['total_peserta'],
                'status' => (string) $row['status'],
                'schedule' => (string) $row['jadwal'],
                'teacher' => (string) $row['namag'],
                'room' => (string) $row['code'],
            ]);

        return Inertia::render('admin/pelajaran/video-conference', [
            'table' => AdminTable::fromCollection(
                $rows,
                $request,
                search: ['title', 'teacher', 'room'],
                filters: ['status'],
            ),
            'statusOptions' => $rows->pluck('status')->unique()->sort()->values()->all(),
        ]);
    }

    public function create(InvestaApi $api): Response
    {
        return Inertia::render('admin/pelajaran/tambah-pelajaran', [
            'nextCode' => (string) ($api->get('admin/pelajaran/lastCode')['number'] ?? ''),
        ]);
    }

    /**
     * Practice and TryOut packages share one layout; `$table` picks the set.
     */
    private function details(string $component, string $table, Request $request, InvestaApi $api, InvestaLookups $lookups): Response
    {
        $rows = collect(InvestaApi::rows($api->get('admin/pelajaran/detail/ListDetail/'.$table)))
            ->map(fn (array $row) => [
                'key' => "{$row['kd_pelajaran']}-{$row['jenis_ujian']}-{$row['kelas']}",
                'code' => (string) $row['kd_pelajaran'],
                'subject' => (string) $row['nm_pelajaran'],
                'examId' => (string) $row['jenis_ujian'],
                'exam' => (string) $row['jenis_ujian_desc'],
                'classId' => (string) $row['kelas'],
                'class' => (string) $row['kelas_desc'],
                'questions' => (int) $row['jml'],
                'minutes' => (int) $row['waktu'],
            ]);

        return Inertia::render($component, [
            'table' => AdminTable::fromCollection(
                $rows,
                $request,
                search: ['subject', 'code'],
                filters: ['examId', 'classId'],
            ),
            'examOptions' => InvestaLookups::options($lookups->examTypes()),
            'classOptions' => InvestaLookups::options($lookups->classes()),
        ]);
    }
}
