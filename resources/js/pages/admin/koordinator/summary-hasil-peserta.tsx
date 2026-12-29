import { Mono } from '@/components/admin/cells';
import CoordinatorReport, {
    nameColumn,
} from '@/components/admin/coordinator-report';
import type { CoordinatorReportProps } from '@/components/admin/coordinator-report';

type Row = {
    key: number;
    uid: string;
    name: string;
    exam: string;
    attempt: number;
    score: number | null;
};

export default function SummaryHasilPeserta(
    props: CoordinatorReportProps<Row>,
) {
    return (
        <CoordinatorReport
            {...props}
            title="Summary Hasil Peserta"
            description="Nilai semua TryOut yang selesai. Peserta yang belum menyelesaikan TryOut tidak tampil."
            columns={[
                nameColumn,
                {
                    label: 'UID',
                    sort: 'uid',
                    render: (row) => <Mono>{row.uid}</Mono>,
                },
                { label: 'TryOut', sort: 'exam', render: (row) => row.exam },
                { label: 'Ke', sort: 'attempt', render: (row) => row.attempt },
                {
                    label: 'Nilai',
                    sort: 'score',
                    render: (row) => (
                        <span className="font-bold text-ink tabular-nums">
                            {row.score ?? '-'}
                        </span>
                    ),
                },
            ]}
            rowKey={(row) => String(row.key)}
        />
    );
}
