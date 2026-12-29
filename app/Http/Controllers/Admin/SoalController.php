<?php

namespace App\Http\Controllers\Admin;

use App\Services\InvestaApi;
use App\Services\InvestaLookups;
use App\Support\AdminTable;
use App\Support\ApiFormat;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Str;
use Inertia\Inertia;
use Inertia\Response;

class SoalController
{
    use SavesChanges;

    // Form field => backend field.
    private const FIELDS = [
        'staticCode' => 'kd_soal_statis',
        'text' => 'soal',
        'a' => 'pil_a',
        'b' => 'pil_b',
        'c' => 'pil_c',
        'd' => 'pil_d',
        'e' => 'pil_e',
        'answer' => 'kunci',
        'solution' => 'solusi',
        'note' => 'keterangan',
    ];

    public function index(Request $request, InvestaApi $api): Response
    {
        $group = $request->string('kelompok')->toString();

        // `soal_statis = 0` asks the backend for every group.
        $response = $api->read('admin/bank/soal/ListSoal/'.AdminTable::page($request), [
            'soal_statis' => $group !== '' ? $group : '0',
        ]);

        $groups = $api->cached('lookup:question-groups', 3600, fn () => collect(InvestaApi::rows($api->get('admin/bank/soal/MataPelajaran')))
            ->pluck('kd_soal_statis')
            ->filter()
            ->sort()
            ->values()
            ->all());

        return Inertia::render('admin/bank-soal/data-soal', [
            'table' => AdminTable::fromPaged($response, fn (array $row) => [
                'code' => (string) $row['kd_soal'],
                'staticCode' => (string) $row['kd_soal_statis'],
                'text' => ApiFormat::plain($row['soal']),
                'answer' => (string) $row['kunci'],
                'note' => (string) ($row['keterangan'] ?? ''),
            ], array_filter(['kelompok' => $group])),
            'groupOptions' => $groups,
        ]);
    }

    public function edit(string $code, Request $request, InvestaApi $api): Response
    {
        $row = $api->get("admin/bank/soal/EditSoal/{$code}");

        return Inertia::render('admin/bank-soal/ubah-soal', [
            'code' => $code,
            // The list page to return to.
            'query' => (object) array_filter($request->only(['kelompok', 'page'])),
            // The text keeps its HTML here, otherwise saving would strip it.
            'question' => array_map(fn (string $field) => (string) ($row[$field] ?? ''), self::FIELDS),
        ]);
    }

    public function store(Request $request, InvestaApi $api): RedirectResponse
    {
        $data = $this->question($request);

        return $this->save('text', function () use ($api, $data) {
            $api->write('admin/bank/soal/StoreSoal', [...$data, 'status_soal' => 1]);
            $api->forget('lookup:question-groups');
        }) ?? to_route('admin.data-soal', ['kelompok' => Str::substr($data['kd_soal_statis'], 0, 3)]);
    }

    public function update(string $code, Request $request, InvestaApi $api): RedirectResponse
    {
        $data = $this->question($request);

        return $this->save('text', function () use ($api, $code, $data) {
            $api->write('admin/bank/soal/UpdateSoal', ['kd_soal' => $code, ...$data]);
            $api->forget('lookup:question-groups');
        }) ?? to_route('admin.data-soal', array_filter($request->only(['kelompok', 'page'])));
    }

    /**
     * Only unused questions: deleting one that was in an exam would lower the
     * scores participants already have.
     */
    public function destroy(string $code, InvestaApi $api): RedirectResponse
    {
        return $this->save(
            'delete',
            fn () => $api->delete("admin/bank/soal/delete/{$code}"),
            conflict: "Soal {$code} sudah dipakai di paket atau ujian, jadi tidak bisa dihapus.",
        ) ?? back();
    }

    /**
     * Questions that are not in the package yet, to pick from.
     */
    public function choose(string $kind, Request $request, InvestaApi $api, InvestaLookups $lookups): Response
    {
        $package = $this->package($request);
        $response = $api->read('admin/data/soal/allSoal', [...$package, 'table' => $kind]);

        $rows = collect(InvestaApi::rows($response))->map(fn (array $row) => [
            'code' => (string) $row['kd_soal'],
            'staticCode' => (string) $row['kd_soal_statis'],
            'group' => Str::substr((string) $row['kd_soal_statis'], 0, 3),
            'text' => ApiFormat::plain($row['soal_len']),
        ]);

        $table = AdminTable::fromCollection(
            $rows,
            $request,
            search: ['code', 'staticCode', 'text'],
            filters: ['group'],
            sorts: ['code', 'staticCode', 'text'],
        );
        $table['query'] += $package;

        return Inertia::render('admin/bank-soal/pilih-soal', [
            'kind' => $kind,
            'package' => $package,
            'packageName' => implode(', ', [
                $lookups->subjects()[$package['pelajaran']] ?? $package['pelajaran'],
                $lookups->examTypes()[$package['jenis']] ?? $package['jenis'],
                $lookups->classes()[$package['kelas']] ?? $package['kelas'],
            ]),
            // Every question of a package shares one duration.
            'minutes' => (int) (InvestaApi::rows($response, 'soal')[0]['waktu'] ?? 0) ?: null,
            'table' => $table,
            'groupOptions' => $rows->pluck('group')->unique()->filter()->sort()->values()->all(),
        ]);
    }

    public function attach(string $kind, Request $request, InvestaApi $api): RedirectResponse
    {
        $package = $this->package($request);
        $data = $request->validate([
            'codes' => ['required', 'array', 'max:100'],
            'codes.*' => ['string', 'alpha_num:ascii', 'distinct'],
            'minutes' => ['required', 'integer', 'min:1', 'max:999'],
        ]);

        return $this->save('codes', function () use ($api, $kind, $package, $data, $request) {
            $current = $api->read('admin/data/soal/DataSoal', [...$package, 'table' => $kind]);
            $last = collect(InvestaApi::rows($current))->max('no_urut');
            $minutes = (int) ($current['waktu'] ?? 0) ?: $data['minutes'];

            // One request each: the backend skips questions already in the
            // package, so a retry after a failure is safe.
            foreach ($data['codes'] as $index => $code) {
                $api->write('admin/data/soal/tambahSoal', [
                    ...$package,
                    'table' => $kind,
                    'kd_soal' => $code,
                    'urutan' => (int) $last + $index + 1,
                    'waktu' => $minutes,
                    'update_by' => Str::limit((string) $request->session()->get('admin.id'), 20, ''),
                ]);
            }
        }) ?? to_route("admin.soal-{$kind}", $package);
    }

    public function detach(string $kind, string $entry, string $code, InvestaApi $api): RedirectResponse
    {
        return $this->save('delete', fn () => $api->write('admin/pelajaran/detail/DeleteSoalLatihan', [
            'table' => $kind === 'latihan' ? 'soal_latihan' : 'soal_ujian',
            'kd_soal_latu' => $entry,
            'kd_soal' => $code,
        ])) ?? back();
    }

    public function latihan(Request $request, InvestaApi $api, InvestaLookups $lookups): Response
    {
        return $this->examQuestions('admin/bank-soal/soal-latihan', 'latihan', $request, $api, $lookups);
    }

    public function tryout(Request $request, InvestaApi $api, InvestaLookups $lookups): Response
    {
        return $this->examQuestions('admin/bank-soal/soal-tryout', 'tryout', $request, $api, $lookups);
    }

    /**
     * The question form as backend fields. Empty fields are sent as '' so the
     * backend clears them.
     *
     * @return array<string, string>
     */
    private function question(Request $request): array
    {
        $data = $request->validate([
            'staticCode' => ['required', 'string', 'alpha_num:ascii', 'min:3', 'max:6'],
            'text' => ['required', 'string', 'max:60000'],
            'a' => ['required', 'string', 'max:500'],
            'b' => ['required', 'string', 'max:500'],
            'c' => ['nullable', 'string', 'max:500', 'required_if:answer,C'],
            'd' => ['nullable', 'string', 'max:500', 'required_if:answer,D'],
            'e' => ['nullable', 'string', 'max:500', 'required_if:answer,E'],
            'answer' => ['required', 'in:A,B,C,D,E'],
            'solution' => ['nullable', 'string', 'max:60000'],
            'note' => ['nullable', 'string', 'max:100'],
        ]);

        return collect(self::FIELDS)
            ->mapWithKeys(fn (string $field, string $key) => [$field => (string) ($data[$key] ?? '')])
            ->all();
    }

    /**
     * @return array{pelajaran: string, jenis: string, kelas: string}
     */
    private function package(Request $request): array
    {
        /** @var array{pelajaran: string, jenis: string, kelas: string} */
        return $request->validate([
            'pelajaran' => ['required', 'string', 'max:10'],
            'jenis' => ['required', 'string', 'max:10'],
            'kelas' => ['required', 'string', 'max:10'],
        ]);
    }

    /**
     * Questions of one package. The backend needs subject, exam type and class
     * together, so the table stays empty until all three are chosen.
     */
    private function examQuestions(string $component, string $table, Request $request, InvestaApi $api, InvestaLookups $lookups): Response
    {
        $selected = [
            'pelajaran' => $request->string('pelajaran')->toString(),
            'jenis' => $request->string('jenis')->toString(),
            'kelas' => $request->string('kelas')->toString(),
        ];

        $tableProps = null;

        if (! in_array('', $selected, true)) {
            $rows = collect(InvestaApi::rows($api->read('admin/data/soal/DataSoal', [...$selected, 'table' => $table])))
                ->sortBy('no_urut')
                ->map(fn (array $row) => [
                    'entry' => (string) $row[$table === 'latihan' ? 'kd_soal_latihan' : 'kd_soal_ujian'],
                    'code' => (string) $row['kd_soal'],
                    'staticCode' => (string) $row['kd_soal_statis'],
                    'order' => (int) $row['no_urut'],
                    'text' => ApiFormat::plain($row['soal_len']),
                    'answer' => (string) $row['kunci'],
                    'minutes' => (int) $row['waktu'],
                ])
                ->values();

            $tableProps = AdminTable::fromCollection($rows, $request, search: ['code', 'staticCode', 'text'], sorts: ['order', 'code', 'staticCode', 'text', 'answer']);
            $tableProps['query'] += $selected;
        }

        return Inertia::render($component, [
            'selected' => $selected,
            'table' => $tableProps,
            'subjectOptions' => InvestaLookups::options($lookups->subjects()),
            'examOptions' => InvestaLookups::options($lookups->examTypes()),
            'classOptions' => InvestaLookups::options($lookups->classes()),
        ]);
    }
}
