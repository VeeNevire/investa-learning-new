<?php

use App\Support\ApiFormat;
use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Client\Factory;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Http;
use Inertia\Testing\AssertableInertia as Assert;

// Endpoints the admin pages read with POST. They only look data up.
const READ_POSTS = ['admin/bank/soal/ListSoal/', 'admin/data/soal/DataSoal', 'admin/data/soal/allSoal', 'admin/hasil/ujian/tryout/detail'];

function paged(array $rows, int $total = 0, int $perPage = 20): array
{
    return [
        'total' => $total ?: count($rows),
        'perPage' => $perPage,
        'page' => 1,
        'lastPage' => (int) max(1, ceil(($total ?: count($rows)) / $perPage)),
        'data' => $rows,
    ];
}

function participant(int $number, array $overrides = []): array
{
    return [
        'uid' => "UID{$number}",
        'userid' => "user{$number}",
        'password' => 'secret-hash',
        'verification' => 'secret-code',
        'nama' => "Peserta {$number}",
        'institusi' => 'Bank Contoh',
        'email' => "peserta{$number}@example.com",
        'telepon' => '0812000000',
        'alamat' => 'Jl. Contoh',
        'tgl_daftar' => sprintf('2026-10-%02d 10:00:00', min(28, $number)),
        'statusaktif' => 'YES',
        'kelas' => 'I',
        'jenis_ujian' => 1,
        ...$overrides,
    ];
}

beforeEach(function () {
    Cache::flush();

    $this->admin = ['id' => 'IDG001', 'name' => 'Admin', 'access' => 'Admin'];

    $result = [
        'noujian' => 'U1',
        'uid' => 'UID1',
        'nama' => 'Peserta 1',
        'nm_pelajaran' => 'TryOut WPPE-A-01',
        'jenis_ujian_desc' => 'WPPE',
        'kelas_desc' => 'Biasa',
        'nilai_lulus' => 2,
        'nilai' => [['jawaban' => 1], ['jawaban' => 1], ['jawaban' => 0]],
    ];

    Http::fake([
        '*/admin/data/soal/JenisUjian' => Http::response([['jenis_ujian_id' => 1, 'jenis_ujian_desc' => 'WPPE']]),
        '*/admin/data/soal/Kelas' => Http::response([['kelas_id' => 'I', 'kelas_desc' => 'Biasa']]),
        '*/admin/data/soal/MateriPelajaran' => Http::response([
            ['kd_pelajaran' => 'P001', 'nm_pelajaran' => 'Latihan WPPE', 'status_pelajaran' => 1],
            ['kd_pelajaran' => 'P002', 'nm_pelajaran' => 'TryOut WMI', 'status_pelajaran' => 0],
        ]),
        '*/admin/pelajaran/StorePelajaran' => Http::response(['kd_pelajaran' => 'P087']),
        '*/admin/pelajaran/UpdatePelajaran' => Http::response(null, 204),
        '*/admin/pelajaran/UpdateStatus' => Http::response(null, 204),
        '*/admin/sertifikat/koordinator' => Http::response(['data' => [['id' => 'PDG002', 'nama' => 'Budi'], ['id' => 'PDG001', 'nama' => 'Ani']]]),
        '*/home/koor/MateriTopik/*' => Http::response(['data' => ['field' => ['AKF', 'ETK'], 'jumlah' => 2, 'data' => [
            ['idg' => 'PDG001', 'uid' => 'UID1', 'nama' => 'Siti', 'kd_soal_statis' => [3, 1], 'total_nilai' => 4],
            ['idg' => 'PDG001', 'uid' => 'UID2', 'nama' => 'Rudi', 'kd_soal_statis' => [0, 0], 'total_nilai' => 0],
        ]]]),
        '*/home/koor/MateritopikDetail/*' => Http::response(['data' => [
            ['idg' => 'PDG001', 'uid' => 'UID1', 'nama' => 'Siti', 'kd_soal_statis' => ['AKF', 'ETK'], 'data' => [[
                'noujian' => 'U1', 'uid' => 'UID1', 'nm_pelajaran' => 'TryOut WMI', 'jenis' => 'tryout', 'ujianke' => 1,
                'tanggal' => '2026-10-15 12:52:41', 'kd_soal_statis' => [3, 1], 'total_nilai' => 4,
            ]]],
            ['idg' => 'PDG001', 'uid' => 'UID2', 'nama' => 'Rudi', 'kd_soal_statis' => ['AKF', 'ETK'], 'data' => []],
        ]]),
        '*/home/koor/SumHasil/*' => Http::response(['data' => [
            ['idg' => 'PDG001', 'uid' => 'UID1', 'nama' => 'Siti', 'hasil' => [
                ['uid' => 'UID1', 'nm_pelajaran' => 'TryOut WMI', 'ujianke' => 2, 'nilai' => null],
                ['uid' => 'UID1', 'nm_pelajaran' => 'TryOut WMI', 'ujianke' => 1, 'nilai' => 70],
            ]],
            ['idg' => 'PDG001', 'uid' => 'UID2', 'nama' => 'Rudi', 'hasil' => []],
        ]]),
        '*/admin/peserta/ListPeserta' => Http::response([
            'data' => [],
            'dataku' => [
                participant(1),
                participant(2, ['nama' => 'Siti Aminah', 'statusaktif' => 'NO']),
                ...array_map(fn ($n) => participant($n), range(3, 25)),
            ],
        ]),
        '*/admin/peserta/UpdatePeserta' => Http::response(null, 204),
        '*/admin/peserta/UpdateStatus/*' => Http::response(null, 204),
        '*/admin/peserta/LogPeserta/UID1?jam24=1' => Http::response(['data' => [
            ['id' => 9, 'uid' => 'UID1', 'start_time' => '21-09-2026 02:53:09', 'mulai' => '2026-09-21 14:53:09', 'end_time' => '21-09-2026 03:08:09', 'jam' => 0, 'menit' => 15, 'detik' => 0, 'IP' => '10.0.0.1'],
            ['id' => 8, 'uid' => 'UID1', 'start_time' => '20-09-2026 08:00:00', 'end_time' => 'Invalid date', 'jam' => null, 'menit' => null, 'detik' => null, 'IP' => null],
        ], 'jam' => 1, 'menit' => 75, 'detik' => 30]),
        '*/admin/peserta/background' => Http::response(['data' => [['id' => 1, 'uid_peserta' => 'UID1', 'instansi' => 'UNY', 'image' => 'card.png']]]),
        '*/admin/pelajaran/ListPelajaran/*' => Http::response(paged([['kd_pelajaran' => 'P001', 'nm_pelajaran' => 'Latihan WPPE', 'status_pelajaran' => 1]], 86)),
        '*/admin/pelajaran/detail/ListDetail/*' => Http::response([[
            'kd_pelajaran' => 'P001', 'nm_pelajaran' => 'Latihan WPPE', 'jenis_ujian' => 1,
            'jenis_ujian_desc' => 'WPPE', 'kelas' => 'I', 'kelas_desc' => 'Biasa', 'jml' => 50, 'waktu' => 120,
        ]]),
        '*/admin/vidcon/TampilJadwal' => Http::response(['data' => [[
            'id_vidcon' => 1, 'title' => 'WAPERD-1', 'total_peserta' => 3, 'status' => 'Belum',
            'jadwal' => 'Wednesday, March 24, 2021 12:00 AM', 'namag' => 'Tunggul', 'code' => 'waperd-1',
        ]]]),
        '*/admin/pelajaran/lastCode' => Http::response(['number' => 'P087']),
        '*/admin/bank/soal/MataPelajaran' => Http::response([['kd_soal_statis' => 'AKF']]),
        '*/admin/bank/soal/ListSoal/*' => Http::response(paged([[
            'kd_soal' => 'S1', 'kd_soal_statis' => 'AKF1', 'soal' => '<p>Berapa <b>beta</b>?</p>',
            'kunci' => 'B', 'keterangan' => 'BUKU 1',
        ]], 4156, 35)),
        '*/admin/bank/soal/EditSoal/S1' => Http::response([
            'kd_soal' => 'S1', 'kd_soal_statis' => 'AKF1', 'soal' => '<p>Berapa <b>beta</b>?</p>',
            'pil_a' => '1', 'pil_b' => '2', 'pil_c' => null, 'pil_d' => null, 'pil_e' => '', 'kunci' => 'B',
            'solusi' => null, 'keterangan' => 'BUKU 1',
        ]),
        '*/admin/bank/soal/StoreSoal' => Http::response(null, 204),
        '*/admin/bank/soal/UpdateSoal' => Http::response(null, 204),
        '*/admin/bank/soal/delete/S1' => Http::response(['message' => 'Soal masih dipakai'], 409),
        '*/admin/bank/soal/delete/*' => Http::response(null, 204),
        '*/admin/data/soal/allSoal' => Http::response([
            'data' => [
                ['kd_soal' => 'S2', 'kd_soal_statis' => 'AKF2', 'soal_len' => '<p>Dua</p>...'],
                ['kd_soal' => 'S3', 'kd_soal_statis' => 'ETK1', 'soal_len' => 'Tiga...'],
            ],
            'soal' => [['kd_soal' => 'S1', 'waktu' => 45]],
        ]),
        '*/admin/data/soal/tambahSoal' => Http::response(null, 204),
        '*/admin/pelajaran/detail/DeleteSoalLatihan' => Http::response(null, 204),
        '*/admin/data/soal/DataSoal' => Http::response(['data' => [[
            'kd_soal_latihan' => 'L1', 'kd_soal_ujian' => 'L1', 'kd_soal' => 'S1', 'kd_soal_statis' => 'AKF1', 'no_urut' => 7, 'soal_len' => '<p>Soal</p>', 'kunci' => 'A', 'waktu' => 45,
        ]], 'waktu' => 45]),
        '*/admin/hasil/ujian/tampil/*' => Http::response(paged([$result], 8923, 30)),
        '*/admin/hasil/ujian/tryout/tampil/*' => Http::response([['kd_pelajaran' => 'P029', 'kelas' => 'II', 'jenis_ujian' => 3, 'nm_pelajaran' => 'TryOut WMI-A-01']]),
        '*/admin/hasil/ujian/tryout/detail' => Http::response([[
            'kd_soal' => 'S73', 'kd_soal_statis' => 'AES002', 'no_urut' => 56, 'soal_len' => '<p>Harga warrant</p>',
            'hasil' => ['total_peserta' => 4, 'jawab_benar' => 1],
        ]]),
        '*/admin/informasi/TampilInformasi/*' => Http::response([['id' => 3, 'idg' => 'IDG001', 'judul' => 'Ujian', 'info' => 'Ujian dilaksanakan']]),
        '*/admin/materi/TampilMateri/*' => Http::response(paged([['no_materi' => 1, 'jenis_ujian_desc' => 'WAPERD', 'topik' => 'Silabus', 'file_name' => 'Silabus', 'link_url' => 'silabus waperd.pdf', 'status_materi' => 1]])),
        '*/admin/peraturan/TampilPeraturan/*' => Http::response(paged([])),
        '*/admin/dokumentasi/TampilDokumentasi/*' => Http::response(paged([])),
        '*/admin/buku/tamu/tampil' => Http::response([['id_btamu' => 1, 'nama' => 'Tamu', 'email' => 'tamu@example.com', 'no_telp' => '0812', 'komentar' => 'Halo', 'tanggal' => '2020-08-09T17:00:00.000Z']]),
        '*/admin/sertifikat/list' => Http::response(['data' => [[
            'id' => 1, 'nama' => 'Alif', 'userid' => 'alif', 'judul' => 'Pelatihan WMI', 'pengajar' => 'Tunggul',
            'nama_ttd1' => 'A', 'nama_ttd2' => 'B', 'status' => 1,
        ]]]),
        '*/admin/sertifikat/template' => Http::response(['data' => [['id' => 1, 'judul' => 'WMI', 'pengajar' => 'Tunggul', 'ttd_1' => 'A', 'ttd_2' => 'B', 'nama_background' => 'Default', 'background' => 'bg.jpg']]]),
        '*/admin/background/list' => Http::response([['id' => 1, 'nama_background' => 'Default', 'background' => 'bg.jpg', 'status' => 1]]),
        '*/admin/logo/list' => Http::response([['id' => 1, 'nama_logo' => 'Logo', 'logo' => 'logo.jpg', 'status' => 1]]),
        '*/admin/ttd/list' => Http::response([['id' => 1, 'nama_ttd' => 'A', 'jabatan' => 'Direktur', 'ttd' => 'ttd.jpg', 'status' => 1]]),
        '*/admin/listAdmin/*' => Http::response(paged([[
            'idg' => 'IDG001', 'namag' => 'Tunggul', 'userg' => 'tunggul', 'passg' => 'secret-hash', 'access' => 'Admin', 'statusaktif' => 'YES',
        ]], 101)),
        '*/admin/statistic/list' => Http::response(['data' => [['category_id' => 1, 'category_desc' => 'Local', 'total_akses' => 1558684]]]),
        '*/admin/statistic/monthly/*' => Http::response(['data' => [['category_id' => 1, 'akses' => 58]]]),
        '*/admin/statistic/date/*' => Http::response(['data' => [['category_id' => 1, 'akses' => 2]]]),
        '*/admin/slider/slide/*' => Http::response(paged([['no_image' => 10, 'file_name' => 'Investa', 'link_url' => 'investa.jpg', 'status_image' => 0]])),
        '*/admin/runningtext/' => Http::response([['id' => 10, 'text' => 'Selamat Tahun Baru', 'status' => 'false']]),
        '*/admin/floatingvideo/' => Http::response(['status' => 200, 'count' => 1, 'data' => [['id' => 2, 'judul' => 'Video', 'link' => 'AsdzdXg63Cg', 'status' => 0]]]),
        '*/home/floatingvideo/setting' => Http::response(['autoplay' => 1, 'mute' => 0, 'video' => []]),
    ]);
});

test('every admin menu renders its own page', function (string $route, string $component) {
    $response = $this->withSession(['admin' => $this->admin])->get(route($route));

    $response->assertOk()->assertInertia(fn (Assert $page) => $page->component($component));

    // Password hashes and verification codes from the backend never reach the page.
    expect($response->getContent())
        ->not->toContain('secret-hash')
        ->not->toContain('secret-code');
})->with([
    ['admin.dashboard', 'admin/dashboard'],
    ['admin.data-peserta', 'admin/peserta/data-peserta'],
    ['admin.card-background', 'admin/peserta/card-background'],
    ['admin.data-pelajaran', 'admin/pelajaran/data-pelajaran'],
    ['admin.detail-latihan', 'admin/pelajaran/detail-latihan'],
    ['admin.detail-tryout', 'admin/pelajaran/detail-tryout'],
    ['admin.video-conference', 'admin/pelajaran/video-conference'],
    ['admin.tambah-pelajaran', 'admin/pelajaran/tambah-pelajaran'],
    ['admin.data-soal', 'admin/bank-soal/data-soal'],
    ['admin.tambah-soal', 'admin/bank-soal/tambah-soal'],
    ['admin.upload-excel', 'admin/bank-soal/upload-excel'],
    ['admin.soal-latihan', 'admin/bank-soal/soal-latihan'],
    ['admin.soal-tryout', 'admin/bank-soal/soal-tryout'],
    ['admin.informasi-hasil', 'admin/hasil-ujian/informasi-hasil'],
    ['admin.laporan-tryout', 'admin/hasil-ujian/laporan-tryout'],
    ['admin.materi-topik', 'admin/koordinator/materi-topik'],
    ['admin.materi-topik-detail', 'admin/koordinator/materi-topik-detail'],
    ['admin.summary-hasil-peserta', 'admin/koordinator/summary-hasil-peserta'],
    ['admin.informasi', 'admin/informasi/data-informasi'],
    ['admin.unduh-materi', 'admin/informasi/unduh-materi'],
    ['admin.unduh-peraturan', 'admin/informasi/unduh-peraturan'],
    ['admin.unduh-dokumentasi', 'admin/informasi/unduh-dokumentasi'],
    ['admin.buku-tamu', 'admin/buku-tamu'],
    ['admin.data-sertifikat', 'admin/sertifikat/data-sertifikat'],
    ['admin.template-sertifikat', 'admin/sertifikat/template-sertifikat'],
    ['admin.background-sertifikat', 'admin/sertifikat/background-sertifikat'],
    ['admin.logo-sertifikat', 'admin/sertifikat/logo-sertifikat'],
    ['admin.tanda-tangan', 'admin/sertifikat/tanda-tangan'],
    ['admin.data-admin', 'admin/pengaturan/data-admin'],
    ['admin.visitor', 'admin/pengaturan/visitor'],
    ['admin.image-slide', 'admin/pengaturan/image-slide'],
    ['admin.running-text', 'admin/pengaturan/running-text'],
    ['admin.floating-video', 'admin/pengaturan/floating-video'],
]);

test('admin pages only read from the backend', function () {
    $this->withSession(['admin' => $this->admin]);

    foreach (['admin.dashboard', 'admin.data-soal', 'admin.informasi-hasil', 'admin.data-admin'] as $route) {
        $this->get(route($route))->assertOk();
    }
    $this->get(route('admin.soal-latihan', ['pelajaran' => 'P001', 'jenis' => '1', 'kelas' => 'I']))->assertOk();
    $this->get(route('admin.laporan-tryout', ['paket' => 'P029|3|II', 'ke' => 2]))->assertOk();

    Http::assertNotSent(fn (Request $request) => str_starts_with($request->url(), config('services.investa_api.url'))
        && $request->method() !== 'GET'
        && ! collect(READ_POSTS)->contains(fn (string $path) => str_contains($request->url(), $path)));
});

test('participants are searched, filtered and paged on the server', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.data-peserta'))
        ->assertInertia(fn (Assert $page) => $page
            ->has('table.rows', 20)
            ->where('table.meta.total', 25)
            ->where('table.meta.lastPage', 2)
            ->where('table.rows.0.exam', 'WPPE')
            ->where('table.rows.0.class', 'Biasa')
            ->missing('table.rows.0.email')
            ->missing('table.rows.0.password')
        );

    $this->get(route('admin.data-peserta', ['q' => 'siti']))
        ->assertInertia(fn (Assert $page) => $page
            ->has('table.rows', 1)
            ->where('table.rows.0.name', 'Siti Aminah')
            ->where('table.query.q', 'siti')
        );

    $this->get(route('admin.data-peserta', ['status' => 'nonaktif']))
        ->assertInertia(fn (Assert $page) => $page->where('table.meta.total', 1));

    $this->get(route('admin.data-peserta', ['page' => 2]))
        ->assertInertia(fn (Assert $page) => $page
            ->has('table.rows', 5)
            ->where('table.meta.from', 21)
        );
});

test('participants keep the order of the backend and sort by every column', function (array $query, string $first, string $last) {
    // The first fake that matches wins, so the shared list has to go.
    Http::swap((new Factory)->fake([
        '*/admin/peserta/ListPeserta' => Http::response(['dataku' => [
            participant(15, ['tgl_daftar' => '2026-10-15 01:00:00', 'nama' => 'Budi']),
            participant(5, ['tgl_daftar' => '2026-10-5 01:00:00', 'nama' => 'ani', 'statusaktif' => 'NO']),
            participant(30, ['tgl_daftar' => '2026-09-30 01:00:00', 'nama' => 'Citra']),
        ]]),
        '*' => Http::response([]),
    ]));

    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.data-peserta', $query))
        ->assertInertia(fn (Assert $page) => $page
            ->where('table.rows.0.uid', $first)
            ->where('table.rows.2.uid', $last)
        );
})->with([
    'newest first' => [[], 'UID15', 'UID30'],
    'oldest first' => [['urut' => 'registeredAt'], 'UID30', 'UID15'],
    'name A-Z' => [['urut' => 'name'], 'UID5', 'UID30'],
    'name Z-A' => [['urut' => '-name'], 'UID30', 'UID5'],
    'uid' => [['urut' => 'uid'], 'UID5', 'UID30'],
    'status' => [['urut' => '-status'], 'UID5', 'UID30'],
]);

test('admins change and switch participants', function () {
    $this->withSession(['admin' => $this->admin])
        ->patch(route('admin.data-peserta.update', 'UID1'), ['name' => 'Nama Baru', 'institution' => '', 'examId' => '1', 'classId' => 'I'])
        ->assertSessionHasNoErrors();
    $this->patch(route('admin.data-peserta.status', 'UID1'), ['active' => false])->assertSessionHasNoErrors();

    // Contact data and the password are left out, so the backend keeps them.
    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'UpdatePeserta')
        && $request->data() == ['uid' => 'UID1', 'nama' => 'Nama Baru', 'institusi' => '', 'jenis_ujian' => '1', 'kelas' => 'I']);
    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'admin/peserta/UpdateStatus/NO/UID1'));
});

test('the participant list is read again after a change', function () {
    $reads = fn () => Http::recorded(fn (Request $request) => str_ends_with($request->url(), 'ListPeserta'))->count();

    $this->withSession(['admin' => $this->admin])->get(route('admin.data-peserta'));
    $this->get(route('admin.data-peserta'));
    expect($reads())->toBe(1);

    $this->patch(route('admin.data-peserta.status', 'UID1'), ['active' => true]);
    $this->get(route('admin.data-peserta'));
    expect($reads())->toBe(2);
});

test('the participant log shows the 24-hour start in WIB', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.data-peserta.log', 'UID1'))
        ->assertInertia(fn (Assert $page) => $page
            ->component('admin/peserta/log-peserta')
            ->where('participant', ['uid' => 'UID1', 'name' => 'Peserta 1'])
            ->where('total', '2 jam 15 menit 30 detik')
            ->where('table.rows.0.started', '21 Sep 2026, 14:53 WIB')
            ->where('table.rows.0.duration', '0 jam 15 menit 0 detik')
            // Older backends send an ambiguous hour, so only the date is shown.
            ->where('table.rows.1.started', '20 Sep 2026')
            ->where('table.rows.1.duration', null)
        );
    $this->get(route('admin.data-peserta.log', 'UID999'))->assertNotFound();

    expect(config('app.timezone'))->toBe('Asia/Jakarta')
        ->and(ApiFormat::date('2020-08-09T17:30:00.000Z', withTime: true))->toBe('10 Agt 2020, 00:30 WIB');
});

test('the participant export holds the filtered rows as text', function () {
    $response = $this->withSession(['admin' => $this->admin])
        ->get(route('admin.data-peserta.excel', ['status' => 'nonaktif']))
        ->assertOk()
        ->assertDownload('peserta-'.now()->format('Y-m-d').'.xlsx');

    $zip = new ZipArchive;
    $zip->open($response->getFile()->getPathname());
    $sheet = (string) $zip->getFromName('xl/worksheets/sheet1.xml');

    expect(substr_count($sheet, '<row>'))->toBe(2)
        ->and($sheet)->toContain('Siti Aminah')
        ->not->toContain('example.com')
        ->not->toContain('0812000000')
        ->not->toContain('secret');
});

test('invalid participant data and coordinators change nothing', function () {
    $this->withSession(['admin' => $this->admin])
        ->patch(route('admin.data-peserta.update', 'UID1'), ['name' => '', 'examId' => '99', 'classId' => 'X'])
        ->assertSessionHasErrors(['name', 'examId', 'classId']);

    $this->withSession(['admin' => ['access' => 'Koordinator'] + $this->admin]);
    $this->patch(route('admin.data-peserta.update', 'UID1'))->assertForbidden();
    $this->patch(route('admin.data-peserta.status', 'UID1'), ['active' => false])->assertForbidden();
    $this->get(route('admin.data-peserta.log', 'UID1'))->assertForbidden();
    $this->get(route('admin.data-peserta.excel'))->assertForbidden();

    Http::assertNotSent(fn (Request $request) => str_contains($request->url(), 'Update'));
});

test('dashboard summaries load after the page', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.dashboard'))
        ->assertInertia(fn (Assert $page) => $page
            ->missing('participants')
            ->missing('exams')
            ->loadDeferredProps(fn (Assert $reload) => $reload
                ->where('participants.total', 25)
                ->where('participants.active', 24)
                ->where('participants.byExam.0', ['exam' => 'WPPE', 'count' => 25])
                ->has('participants.recent', 5)
                ->missing('participants.recent.0.email')
                ->where('exams.subjects', 86)
                ->where('exams.questions', 4156)
                ->where('exams.results', 8923)
                ->where('exams.recentResults.0.score', 2)
            )
        );
});

test('visitor counts per month and day load after the page', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.visitor', ['bulan' => '2026-10', 'tanggal' => '2026-10-19']))
        ->assertInertia(fn (Assert $page) => $page
            ->where('categories.0.total', 1558684)
            ->where('selected', ['bulan' => '2026-10', 'tanggal' => '2026-10-19'])
            ->loadDeferredProps(fn (Assert $reload) => $reload
                ->where('monthly.1', 58)
                ->where('daily.1', 2)
            )
        );

    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'admin/statistic/monthly/2026/10'));
    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'admin/statistic/date/2026-10-19'));
});

test('exam results are scored from the answers', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.informasi-hasil'))
        ->assertInertia(fn (Assert $page) => $page
            ->where('table.meta.total', 8923)
            ->where('table.rows.0.score', 2)
            ->where('table.rows.0.passed', true)
            ->missing('table.rows.0.nilai')
        );
});

test('exam results are filtered and sorted by the backend', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.informasi-hasil', ['q' => 'Siti', 'examId' => '1', 'classId' => 'I', 'urut' => '-name', 'page' => 2]))
        ->assertInertia(fn (Assert $page) => $page
            ->where('table.query', ['q' => 'Siti', 'examId' => '1', 'classId' => 'I', 'urut' => '-name'])
            ->has('examOptions', 1)
        );

    Http::assertSent(fn (Request $request) => str_contains($request->url(), 'admin/hasil/ujian/tampil/2?')
        && $request->data() === ['q' => 'Siti', 'jenis_ujian' => '1', 'kelas' => 'I', 'urut' => '-nama']);
});

test('subjects are filtered and sorted', function (array $query, array $codes) {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.data-pelajaran', $query))
        ->assertInertia(fn (Assert $page) => $page
            ->where('table.rows', fn ($rows) => $rows->pluck('code')->all() === $codes)
        );
})->with([
    [[], ['P002', 'P001']],
    [['urut' => 'name'], ['P001', 'P002']],
    [['urut' => '-name'], ['P002', 'P001']],
    [['urut' => 'password'], ['P002', 'P001']],
    [['status' => 'aktif'], ['P001']],
    [['q' => 'wmi'], ['P002']],
]);

test('admins add, rename and switch subjects', function () {
    $this->withSession(['admin' => $this->admin])->from(route('admin.data-pelajaran', ['urut' => 'name']));

    $this->patch(route('admin.data-pelajaran.rename', 'P001'), ['name' => 'Latihan Baru'])
        ->assertRedirect(route('admin.data-pelajaran', ['urut' => 'name']));
    $this->patch(route('admin.data-pelajaran.status', 'P001'), ['active' => false])->assertRedirect();
    $this->post(route('admin.data-pelajaran.store'), ['name' => 'TryOut Baru'])
        ->assertRedirect(route('admin.data-pelajaran'));

    foreach ([
        'UpdatePelajaran' => ['kd_pelajaran' => 'P001', 'nm_pelajaran' => 'Latihan Baru'],
        'UpdateStatus' => ['kd_pelajaran' => 'P001', 'status' => 0],
        'StorePelajaran' => ['kd_pelajaran' => 'P087', 'nm_pelajaran' => 'TryOut Baru'],
    ] as $endpoint => $data) {
        Http::assertSent(fn (Request $request) => str_ends_with($request->url(), $endpoint) && $request->data() == $data);
    }
});

test('a subject is not sent without a name, by a coordinator, or reported saved when the backend fails', function () {
    $this->withSession(['admin' => $this->admin])
        ->patch(route('admin.data-pelajaran.rename', 'P001'), ['name' => ' '])
        ->assertSessionHasErrors('name');
    $this->withSession(['admin' => ['access' => 'Koordinator'] + $this->admin])
        ->patch(route('admin.data-pelajaran.rename', 'P001'), ['name' => 'Baru'])
        ->assertForbidden();

    Http::assertNotSent(fn (Request $request) => $request->method() === 'POST');

    Http::fake(['*' => fn () => throw new ConnectionException('timeout')]);
    $this->withSession(['admin' => $this->admin])
        ->patch(route('admin.data-pelajaran.status', 'P001'), ['active' => true])
        ->assertSessionHasErrors('active');
});

test('admins add, change and delete questions', function () {
    $form = ['staticCode' => 'AKF2', 'text' => '<b>Baru</b>', 'a' => '1', 'b' => '2', 'answer' => 'B'];
    $sent = [
        'kd_soal_statis' => 'AKF2', 'soal' => '<b>Baru</b>', 'pil_a' => '1', 'pil_b' => '2', 'pil_c' => '',
        'pil_d' => '', 'pil_e' => '', 'kunci' => 'B', 'solusi' => '', 'keterangan' => '',
    ];

    $this->withSession(['admin' => $this->admin])
        ->post(route('admin.data-soal.store'), $form)
        ->assertRedirect(route('admin.data-soal', ['kelompok' => 'AKF']));
    $this->get(route('admin.data-soal.edit', ['code' => 'S1', 'page' => 3]))
        ->assertInertia(fn (Assert $page) => $page
            ->component('admin/bank-soal/ubah-soal')
            ->where('question.text', '<p>Berapa <b>beta</b>?</p>')
            ->where('question.c', '')
            ->where('query', ['page' => '3'])
        );
    $this->put(route('admin.data-soal.update', ['code' => 'S1', 'page' => 3]), $form)
        ->assertRedirect(route('admin.data-soal', ['page' => 3]));
    $this->delete(route('admin.data-soal.destroy', 'S2'))->assertSessionHasNoErrors();
    $this->delete(route('admin.data-soal.destroy', 'S1'))
        ->assertSessionHasErrors(['delete' => 'Soal S1 sudah dipakai di paket atau ujian, jadi tidak bisa dihapus.']);

    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'StoreSoal') && $request->data() == [...$sent, 'status_soal' => 1]);
    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'UpdateSoal') && $request->data() == [...$sent, 'kd_soal' => 'S1']);
    // Older backends only know the unconditional GET, so this must stay DELETE.
    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'delete/S2') && $request->method() === 'DELETE');
});

test('questions are added to and taken out of a package', function () {
    $package = ['pelajaran' => 'P001', 'jenis' => '1', 'kelas' => 'I'];

    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.paket-soal.choose', ['kind' => 'latihan', 'group' => 'ETK', ...$package]))
        ->assertInertia(fn (Assert $page) => $page
            ->component('admin/bank-soal/pilih-soal')
            ->where('packageName', 'Latihan WPPE, WPPE, Biasa')
            ->where('minutes', 45)
            ->where('table.rows', [['code' => 'S3', 'staticCode' => 'ETK1', 'group' => 'ETK', 'text' => 'Tiga...']])
            ->where('table.query', ['group' => 'ETK', ...$package])
            ->where('groupOptions', ['AKF', 'ETK'])
        );

    // The package already runs 45 minutes and ends at number 7.
    $this->post(route('admin.paket-soal.attach', ['kind' => 'latihan', ...$package]), ['codes' => ['S2', 'S3'], 'minutes' => 90])
        ->assertRedirect(route('admin.soal-latihan', $package));
    $this->delete(route('admin.paket-soal.detach', ['kind' => 'tryout', 'entry' => 'L1', 'code' => 'S1']))->assertSessionHasNoErrors();

    foreach (['S2' => 8, 'S3' => 9] as $code => $order) {
        Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'tambahSoal') && $request->data() == [
            ...$package, 'table' => 'latihan', 'kd_soal' => $code, 'urutan' => $order, 'waktu' => 45, 'update_by' => 'IDG001',
        ]);
    }

    Http::assertSent(fn (Request $request) => str_ends_with($request->url(), 'DeleteSoalLatihan')
        && $request->data() == ['table' => 'soal_ujian', 'kd_soal_latu' => 'L1', 'kd_soal' => 'S1']);
});

test('invalid questions and coordinators change nothing', function () {
    $package = ['pelajaran' => 'P001', 'jenis' => '1', 'kelas' => 'I'];

    $this->withSession(['admin' => $this->admin])
        ->post(route('admin.data-soal.store'), ['staticCode' => 'A-1', 'text' => 'x', 'a' => '1', 'b' => '2', 'answer' => 'D'])
        ->assertSessionHasErrors(['staticCode', 'd']);
    $this->post(route('admin.paket-soal.attach', 'latihan'), ['codes' => ['S2'], 'minutes' => 90])
        ->assertSessionHasErrors(['pelajaran', 'jenis', 'kelas']);
    $this->post(route('admin.paket-soal.attach', ['kind' => 'latihan', ...$package]), ['codes' => [], 'minutes' => 0])
        ->assertSessionHasErrors(['codes', 'minutes']);

    $this->withSession(['admin' => ['access' => 'Koordinator'] + $this->admin]);
    $this->get(route('admin.data-soal.edit', 'S1'))->assertForbidden();
    $this->post(route('admin.data-soal.store'))->assertForbidden();
    $this->put(route('admin.data-soal.update', 'S1'))->assertForbidden();
    $this->delete(route('admin.data-soal.destroy', 'S2'))->assertForbidden();
    $this->post(route('admin.paket-soal.attach', 'latihan'))->assertForbidden();
    $this->delete(route('admin.paket-soal.detach', ['kind' => 'latihan', 'entry' => 'L1', 'code' => 'S1']))->assertForbidden();

    Http::assertNothingSent();
});

test('coordinator reports show the participants of the chosen coordinator', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.materi-topik'))
        ->assertInertia(fn (Assert $page) => $page
            ->where('table', null)
            ->where('coordinatorOptions.0', ['value' => 'PDG001', 'label' => 'Ani (PDG001)'])
        );

    $this->get(route('admin.materi-topik', ['koordinator' => 'PDG001', 'urut' => '-scores.0']))
        ->assertInertia(fn (Assert $page) => $page
            ->where('table.topics', ['AKF', 'ETK'])
            ->has('table.rows', 2)
            ->where('table.rows.0', ['uid' => 'UID1', 'name' => 'Siti', 'scores' => [3, 1], 'total' => 4])
            ->where('table.query', ['urut' => '-scores.0', 'koordinator' => 'PDG001'])
        );

    $this->get(route('admin.materi-topik-detail', ['koordinator' => 'PDG001']))
        ->assertInertia(fn (Assert $page) => $page
            ->has('table.rows', 1)
            ->where('table.rows.0.number', 'U1')
            ->where('table.rows.0.exam', 'TryOut WMI')
            ->where('table.rows.0.scores', [3, 1])
        );

    $this->get(route('admin.summary-hasil-peserta', ['koordinator' => 'PDG001']))
        ->assertInertia(fn (Assert $page) => $page
            ->has('table.rows', 2)
            ->where('table.rows.0.score', 70)
            ->where('table.rows.1.score', null)
        );
});

test('a coordinator only sees their own group', function () {
    $this->withSession(['admin' => ['id' => 'PDG001', 'name' => 'Ani', 'access' => 'Koordinator']]);

    $this->get(route('admin.materi-topik'))
        ->assertInertia(fn (Assert $page) => $page->where('selected', 'PDG001')->has('table.rows', 2));
    $this->get(route('admin.materi-topik', ['koordinator' => 'PDG002']))
        ->assertInertia(fn (Assert $page) => $page->where('table', null));

    Http::assertNotSent(fn (Request $request) => str_contains($request->url(), 'PDG002'));
});

test('question text is sent as plain text', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.data-soal'))
        ->assertInertia(fn (Assert $page) => $page->where('table.rows.0.text', 'Berapa beta?'));
});

test('package questions wait until subject, exam type and class are chosen', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.soal-tryout', ['pelajaran' => 'P001']))
        ->assertInertia(fn (Assert $page) => $page->where('table', null));

    $this->get(route('admin.soal-tryout', ['pelajaran' => 'P001', 'jenis' => '1', 'kelas' => 'I']))
        ->assertInertia(fn (Assert $page) => $page
            ->has('table.rows', 1)
            ->where('table.query.pelajaran', 'P001')
        );

    Http::assertSent(fn (Request $request) => str_contains($request->url(), 'admin/data/soal/DataSoal')
        && $request['table'] === 'tryout');
});

test('uploaded files link to the old site', function () {
    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.unduh-materi'))
        ->assertInertia(fn (Assert $page) => $page
            ->where('table.rows.0.url', 'https://investaprima.com/public/assets/materi/silabus%20waperd.pdf')
        );
});

test('an unreachable backend shows a notice inside the admin panel', function () {
    Http::fake(['*' => fn () => throw new ConnectionException('timeout')]);

    $this->withSession(['admin' => $this->admin])
        ->get(route('admin.data-pelajaran'))
        ->assertStatus(503)
        ->assertInertia(fn (Assert $page) => $page
            ->component('admin/api-unavailable')
            ->where('message', 'Server data tidak dapat dihubungi. Coba lagi beberapa saat lagi.')
        );
});

test('admin pages redirect guests to the admin login', function () {
    $this->get(route('admin.dashboard'))->assertRedirect(route('admin.login'));
    $this->get(route('admin.data-peserta'))->assertRedirect(route('admin.login'));
});

test('unknown admin pages are not found', function () {
    $this->withSession(['admin' => $this->admin])
        ->get('/admin/halaman-lain')
        ->assertNotFound();
});
