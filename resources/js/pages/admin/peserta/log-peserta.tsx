import { router } from '@inertiajs/react';
import { Mono } from '@/components/admin/cells';
import DataTable from '@/components/admin/data-table';
import type { Column } from '@/components/admin/data-table';
import type { ServerTable } from '@/components/admin/types';
import { Button, PageIntro } from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';
import admin from '@/routes/admin';

type Session = {
    id: number;
    started: string;
    duration: string | null;
    ip: string;
};

const columns: Column<Session>[] = [
    { label: 'No.', render: (_, index) => index + 1 },
    { label: 'Mulai', sort: 'id', render: (row) => row.started },
    {
        label: 'Durasi',
        sort: 'seconds',
        render: (row) => row.duration ?? 'Tidak tercatat',
    },
    { label: 'IP', sort: 'ip', render: (row) => <Mono>{row.ip || '-'}</Mono> },
];

export default function LogPeserta({
    participant,
    total,
    table,
}: {
    participant: { uid: string; name: string };
    total: string;
    table: ServerTable<Session>;
}) {
    return (
        <AdminLayout title="Log Peserta">
            <PageIntro
                description={`Riwayat login ${participant.name} (${participant.uid}). Total waktu tercatat: ${total}.`}
                actions={
                    <Button
                        variant="secondary"
                        onClick={() => router.visit(admin.dataPeserta.url())}
                    >
                        Kembali
                    </Button>
                }
            />
            <DataTable
                table={table}
                columns={columns}
                rowKey={(row) => String(row.id)}
                emptyText="Peserta ini belum pernah login."
            />
        </AdminLayout>
    );
}
