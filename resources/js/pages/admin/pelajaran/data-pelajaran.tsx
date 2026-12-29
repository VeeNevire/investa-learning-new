import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import {
    rename,
    status,
} from '@/actions/App/Http/Controllers/Admin/PelajaranController';
import { Mono, Strong } from '@/components/admin/cells';
import DataTable, { StatusToggle } from '@/components/admin/data-table';
import type { Column } from '@/components/admin/data-table';
import type { ServerTable } from '@/components/admin/types';
import {
    Badge,
    Button,
    Dialog,
    fieldClass,
    FormField,
    PageIntro,
    toast,
    useCanEdit,
} from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';
import admin from '@/routes/admin';

type Subject = { code: string; name: string; status: 'aktif' | 'nonaktif' };

const saveStatus = (subject: Subject, active: boolean) =>
    router.patch(
        status.url(subject.code),
        { active },
        {
            preserveScroll: true,
            preserveState: true,
            onSuccess: () =>
                toast(`${subject.name} ${active ? 'aktif' : 'nonaktif'}.`),
            onError: (errors) => toast(errors.active),
        },
    );

export default function DataPelajaran({
    table,
}: {
    table: ServerTable<Subject>;
}) {
    const canEdit = useCanEdit();
    const [editing, setEditing] = useState<Subject | null>(null);

    const columns: Column<Subject>[] = [
        {
            label: 'Kd Pelajaran',
            sort: 'code',
            render: (row) => <Mono>{row.code}</Mono>,
        },
        {
            label: 'Mata Pelajaran',
            sort: 'name',
            render: (row) => <Strong>{row.name}</Strong>,
        },
        {
            label: 'Status',
            sort: 'status',
            render: (row) =>
                canEdit ? (
                    <StatusToggle
                        initial={row.status === 'aktif'}
                        label={`Pelajaran ${row.name}`}
                        onSave={(active) => saveStatus(row, active)}
                    />
                ) : (
                    <Badge tone={row.status === 'aktif' ? 'green' : 'slate'}>
                        {row.status === 'aktif' ? 'Aktif' : 'Nonaktif'}
                    </Badge>
                ),
        },
    ];

    if (canEdit) {
        columns.push({
            label: 'Menu',
            render: (row) => (
                <Button variant="ghost" onClick={() => setEditing(row)}>
                    Ubah
                </Button>
            ),
        });
    }

    return (
        <AdminLayout title="Data Pelajaran">
            <PageIntro description="Mata pelajaran yang menjadi dasar bank soal dan TryOut." />
            <DataTable
                title="Daftar mata pelajaran"
                table={table}
                columns={columns}
                rowKey={(row) => row.code}
                search
                filters={[
                    {
                        key: 'status',
                        label: 'Status',
                        options: [
                            { value: 'aktif', label: 'Aktif' },
                            { value: 'nonaktif', label: 'Nonaktif' },
                        ],
                    },
                ]}
                actions={
                    canEdit && (
                        <Button
                            icon="plus"
                            onClick={() =>
                                router.visit(admin.tambahPelajaran.url())
                            }
                        >
                            Tambah Pelajaran
                        </Button>
                    )
                }
            />
            {editing && (
                <RenameDialog
                    subject={editing}
                    onClose={() => setEditing(null)}
                />
            )}
        </AdminLayout>
    );
}

function RenameDialog({
    subject,
    onClose,
}: {
    subject: Subject;
    onClose: () => void;
}) {
    const form = useForm({ name: subject.name });

    return (
        <Dialog label={`Ubah pelajaran ${subject.code}`} onClose={onClose}>
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.patch(rename.url(subject.code), {
                        preserveScroll: true,
                        preserveState: true,
                        onSuccess: () => {
                            onClose();
                            toast('Nama pelajaran disimpan.');
                        },
                    });
                }}
                className="space-y-5"
            >
                <FormField
                    label={`Nama Pelajaran (${subject.code})`}
                    error={form.errors.name}
                >
                    <input
                        type="text"
                        value={form.data.name}
                        onChange={(event) =>
                            form.setData('name', event.target.value)
                        }
                        required
                        maxLength={100}
                        aria-invalid={form.errors.name ? true : undefined}
                        className={fieldClass}
                    />
                </FormField>
                <div className="flex gap-2">
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="rounded-xl bg-brand px-5 py-2.5 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60"
                    >
                        Simpan
                    </button>
                    <Button variant="secondary" onClick={onClose}>
                        Batal
                    </Button>
                </div>
            </form>
        </Dialog>
    );
}
