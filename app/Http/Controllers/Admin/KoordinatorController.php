<?php

namespace App\Http\Controllers\Admin;

use App\Services\InvestaApi;
use App\Support\AdminTable;
use App\Support\ApiFormat;
use Closure;
use Illuminate\Http\Request;
use Inertia\Inertia;
use Inertia\Response;

/**
 * Reports about the participants of one coordinator (`?koordinator=`). A topic
 * is the first three letters of a question's static code, e.g. "AKF".
 */
class KoordinatorController
{
    private const TTL = 60;

    // Seconds. The backend goes through every answer of the group.
    private const TIMEOUT = 30;

    public function __construct(private InvestaApi $api) {}

    /**
     * Correct answers per topic, one row per participant.
     */
    public function materiTopik(Request $request): Response
    {
        return $this->report('materi-topik', $request, function (string $id) {
            $data = $this->data("home/koor/MateriTopik/{$id}");

            return [
                'topics' => $data['field'] ?? [],
                'rows' => array_map(fn (array $row) => [
                    'uid' => (string) $row['uid'],
                    'name' => (string) $row['nama'],
                    'scores' => $row['kd_soal_statis'],
                    'total' => (int) $row['total_nilai'],
                ], InvestaApi::rows($data)),
            ];
        });
    }

    /**
     * Correct answers per topic, one row per finished exam.
     */
    public function materiTopikDetail(Request $request): Response
    {
        return $this->report('materi-topik-detail', $request, function (string $id) {
            $participants = InvestaApi::rows($this->data("home/koor/MateritopikDetail/{$id}"), null);

            return [
                'topics' => $participants[0]['kd_soal_statis'] ?? [],
                'rows' => collect($participants)->flatMap(fn (array $participant) => array_map(fn (array $exam) => [
                    'number' => (string) $exam['noujian'],
                    'uid' => (string) $participant['uid'],
                    'name' => (string) $participant['nama'],
                    'exam' => (string) $exam['nm_pelajaran'],
                    'type' => (string) $exam['jenis'],
                    'attempt' => (int) $exam['ujianke'],
                    'takenAt' => (string) $exam['tanggal'],
                    'date' => ApiFormat::date($exam['tanggal']),
                    'scores' => $exam['kd_soal_statis'],
                    'total' => (int) $exam['total_nilai'],
                ], InvestaApi::rows($participant)))->all(),
            ];
        }, ['type']);
    }

    /**
     * Score of every finished TryOut.
     */
    public function summary(Request $request): Response
    {
        return $this->report('summary-hasil-peserta', $request, function (string $id) {
            $participants = InvestaApi::rows($this->data("home/koor/SumHasil/{$id}"), null);

            return [
                'topics' => [],
                'rows' => collect($participants)->flatMap(fn (array $participant) => array_map(fn (array $exam) => [
                    'uid' => (string) $participant['uid'],
                    'name' => (string) $participant['nama'],
                    'exam' => (string) $exam['nm_pelajaran'],
                    'attempt' => (int) $exam['ujianke'],
                    'score' => isset($exam['nilai']) ? (int) $exam['nilai'] : null,
                ], InvestaApi::rows($participant, 'hasil')))
                    ->sortBy([['name', 'asc'], ['uid', 'asc'], ['exam', 'asc'], ['attempt', 'asc']])
                    ->values()
                    ->map(fn (array $row, int $index) => ['key' => $index, ...$row])
                    ->all(),
            ];
        });
    }

    /**
     * @param  Closure(string): array{topics: list<string>, rows: array<int, array<string, mixed>>}  $load
     * @param  list<string>  $filters
     */
    private function report(string $page, Request $request, Closure $load, array $filters = []): Response
    {
        $options = $this->coordinators($request);
        $selected = $request->string('koordinator')->toString();

        if ($selected === '' && count($options) === 1) {
            $selected = $options[0]['value'];
        }

        $table = null;

        // Only ids from the list, so a coordinator cannot open another group.
        if (in_array($selected, array_column($options, 'value'), true)) {
            $report = $this->api->cached("{$page}:{$selected}", self::TTL, fn () => $load(rawurlencode($selected)));

            $table = AdminTable::fromCollection(
                collect($report['rows']),
                $request,
                search: ['name', 'uid', 'exam'],
                filters: $filters,
                sorts: [
                    'name', 'uid', 'number', 'exam', 'attempt', 'takenAt', 'score', 'total',
                    ...array_map(fn (int $index) => "scores.{$index}", array_keys($report['topics'])),
                ],
            );
            $table['query']['koordinator'] = $selected;
            $table['topics'] = $report['topics'];
        }

        return Inertia::render("admin/koordinator/{$page}", [
            'coordinatorOptions' => $options,
            'selected' => $table === null ? '' : $selected,
            'table' => $table,
            'reportUrl' => config('services.investa_api.legacy_report_url'),
        ]);
    }

    /**
     * Admins choose any active coordinator; coordinators only see themselves.
     *
     * @return list<array{value: string, label: string}>
     */
    private function coordinators(Request $request): array
    {
        $admin = $request->session()->get('admin');

        if ($admin['access'] !== 'Admin') {
            return [['value' => $admin['id'], 'label' => $admin['name']]];
        }

        return array_values($this->api->cached('coordinators', self::TTL, fn () => collect(InvestaApi::rows($this->api->get('admin/sertifikat/koordinator')))
            ->map(fn (array $row) => ['value' => (string) $row['id'], 'label' => "{$row['nama']} ({$row['id']})"])
            ->sortBy('label', SORT_NATURAL | SORT_FLAG_CASE)
            ->all()));
    }

    /**
     * @return array<mixed>
     */
    private function data(string $path): array
    {
        return (array) ($this->api->get($path, timeout: self::TIMEOUT)['data'] ?? []);
    }
}
