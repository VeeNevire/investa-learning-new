import { Mono, Strong } from '@/components/admin/cells';
import DataTable from '@/components/admin/data-table';
import type { Column } from '@/components/admin/data-table';
import type { ExamResult, Option, ServerTable } from '@/components/admin/types';
import { Badge, PageIntro } from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';
import { cn } from '@/lib/utils';

const columns: Column<ExamResult>[] = [
    { label: 'No', render: (_, index) => index + 1 },
    {
        label: 'No Ujian',
        sort: 'number',
        render: (row) => <Mono>{row.number}</Mono>,
    },
    {
        label: 'Nama Ujian',
        sort: 'examName',
        render: (row) => <Strong>{row.examName}</Strong>,
    },
    { label: 'Jenis Ujian', sort: 'exam', render: (row) => row.exam },
    { label: 'Kelas', sort: 'class', render: (row) => row.class },
    { label: 'UID', sort: 'uid', render: (row) => <Mono>{row.uid}</Mono> },
    { label: 'Nama Peserta', sort: 'name', render: (row) => row.name },
    {
        label: 'Nilai',
        sort: 'score',
        render: (row) => (
            <span
                className={cn(
                    'font-bold tabular-nums',
                    row.passed ? 'text-emerald-600' : 'text-red-600',
                )}
            >
                {row.score}
                <span className="ml-1 text-xs font-normal text-slate-400">
                    / {row.passing}
                </span>
            </span>
        ),
    },
    {
        label: 'Status',
        render: (row) => (
            <Badge tone={row.passed ? 'green' : 'red'}>
                {row.passed ? 'Lulus' : 'Tidak lulus'}
            </Badge>
        ),
    },
];

export default function InformasiHasil({
    table,
    examOptions,
    classOptions,
}: {
    table: ServerTable<ExamResult>;
    examOptions: Option[];
    classOptions: Option[];
}) {
    return (
        <AdminLayout title="Informasi Hasil">
            <PageIntro description="Hasil ujian peserta, terbaru lebih dulu. Nilai dihitung 1 poin per jawaban benar dan dibandingkan dengan batas lulus jenis ujiannya." />
            <DataTable
                title="Peserta yang menyelesaikan ujian"
                table={table}
                columns={columns}
                rowKey={(row) => row.number}
                search
                filters={[
                    {
                        key: 'examId',
                        label: 'Jenis Ujian',
                        options: examOptions,
                    },
                    { key: 'classId', label: 'Kelas', options: classOptions },
                ]}
            />
        </AdminLayout>
    );
}
