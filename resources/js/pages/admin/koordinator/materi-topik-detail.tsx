import { Mono } from '@/components/admin/cells';
import CoordinatorReport, {
    nameColumn,
    topicColumns,
} from '@/components/admin/coordinator-report';
import type { CoordinatorReportProps } from '@/components/admin/coordinator-report';

type Row = {
    number: string;
    uid: string;
    name: string;
    exam: string;
    type: string;
    attempt: number;
    date: string;
    scores: number[];
    total: number;
};

export default function MateriTopikDetail(props: CoordinatorReportProps<Row>) {
    return (
        <CoordinatorReport
            {...props}
            title="Materi Topik Detail"
            description="Jumlah jawaban benar per topik untuk setiap latihan dan TryOut yang selesai."
            columns={[
                nameColumn,
                {
                    label: 'No Ujian',
                    sort: 'number',
                    render: (row) => <Mono>{row.number}</Mono>,
                },
                {
                    label: 'Ujian',
                    sort: 'exam',
                    render: (row) => row.exam,
                    className: 'whitespace-nowrap',
                },
                { label: 'Ke', sort: 'attempt', render: (row) => row.attempt },
                {
                    label: 'Tanggal',
                    sort: 'takenAt',
                    render: (row) => row.date,
                    className: 'whitespace-nowrap',
                },
                ...topicColumns(props.table?.topics ?? []),
            ]}
            rowKey={(row) => row.number}
            filters={[
                {
                    key: 'type',
                    label: 'Jenis',
                    options: [
                        { value: 'latihan', label: 'Latihan' },
                        { value: 'tryout', label: 'TryOut' },
                    ],
                },
            ]}
        />
    );
}
