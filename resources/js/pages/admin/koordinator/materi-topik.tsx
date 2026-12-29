import { Mono } from '@/components/admin/cells';
import CoordinatorReport, {
    nameColumn,
    topicColumns,
} from '@/components/admin/coordinator-report';
import type { CoordinatorReportProps } from '@/components/admin/coordinator-report';

type Row = { uid: string; name: string; scores: number[]; total: number };

export default function MateriTopik(props: CoordinatorReportProps<Row>) {
    return (
        <CoordinatorReport
            {...props}
            title="Materi Topik"
            description="Jumlah jawaban benar tiap peserta per topik, dari semua latihan dan TryOut yang selesai."
            columns={[
                nameColumn,
                {
                    label: 'UID',
                    sort: 'uid',
                    render: (row) => <Mono>{row.uid}</Mono>,
                },
                ...topicColumns(props.table?.topics ?? []),
            ]}
            rowKey={(row) => row.uid}
        />
    );
}
