import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import {
    download,
    log,
    status,
    update,
} from '@/actions/App/Http/Controllers/Admin/PesertaController';
import { Mono, Strong } from '@/components/admin/cells';
import DataTable, {
    RowActions,
    StatusToggle,
} from '@/components/admin/data-table';
import type { Column } from '@/components/admin/data-table';
import type { Option, ServerTable } from '@/components/admin/types';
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

type Participant = {
    uid: string;
    userId: string;
    name: string;
    institution: string;
    classId: string;
    class: string;
    examId: string;
    exam: string;
    registered: string;
    status: 'aktif' | 'nonaktif';
};

const columns: Column<Participant>[] = [
    { label: 'No.', render: (_, index) => index + 1 },
    { label: 'UID', sort: 'uid', render: (row) => <Mono>{row.uid}</Mono> },
    { label: 'User ID', sort: 'userId', render: (row) => row.userId },
    {
        label: 'Nama',
        sort: 'name',
        render: (row) => <Strong>{row.name}</Strong>,
    },
    {
        label: 'Institusi',
        sort: 'institution',
        render: (row) => row.institution || '-',
    },
    { label: 'Kelas', sort: 'class', render: (row) => row.class },
    {
        label: 'Jenis Ujian',
        sort: 'exam',
        render: (row) => <Badge tone="brand">{row.exam}</Badge>,
    },
    {
        label: 'Tgl. Registrasi',
        sort: 'registeredAt',
        render: (row) => row.registered,
        className: 'whitespace-nowrap',
    },
];

const saveStatus = (participant: Participant, active: boolean) =>
    router.patch(
        status.url(participant.uid),
        { active },
        {
            preserveScroll: true,
            preserveState: true,
            onSuccess: () =>
                toast(
                    `Akun ${participant.name} ${active ? 'aktif' : 'nonaktif'}.`,
                ),
            onError: (errors) => toast(errors.active),
        },
    );

export default function DataPeserta({
    table,
    examOptions,
    classOptions,
}: {
    table: ServerTable<Participant>;
    examOptions: Option[];
    classOptions: Option[];
}) {
    const canEdit = useCanEdit();
    const [editing, setEditing] = useState<Participant | null>(null);

    const statusColumn: Column<Participant> = {
        label: 'Status',
        sort: 'status',
        render: (row) =>
            canEdit ? (
                <StatusToggle
                    initial={row.status === 'aktif'}
                    label={`Akun ${row.name}`}
                    onSave={(active) => saveStatus(row, active)}
                />
            ) : (
                <Badge tone={row.status === 'aktif' ? 'green' : 'slate'}>
                    {row.status === 'aktif' ? 'Aktif' : 'Nonaktif'}
                </Badge>
            ),
    };

    const menu: Column<Participant> = {
        label: 'Menu',
        render: (row) => (
            <RowActions>
                <Button variant="ghost" onClick={() => setEditing(row)}>
                    Ubah
                </Button>
                <Button
                    variant="ghost"
                    onClick={() => router.visit(log.url(row.uid))}
                >
                    Log
                </Button>
            </RowActions>
        ),
    };

    return (
        <AdminLayout title="Data Peserta">
            <PageIntro description="Daftar peserta terdaftar beserta jenis ujian, kelas, dan status akun. Akun nonaktif tidak bisa login." />
            <DataTable
                table={table}
                columns={[...columns, statusColumn, ...(canEdit ? [menu] : [])]}
                rowKey={(row) => row.uid}
                search
                filters={[
                    {
                        key: 'examId',
                        label: 'Jenis Ujian',
                        options: examOptions,
                    },
                    { key: 'classId', label: 'Kelas', options: classOptions },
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
                            variant="secondary"
                            icon="document"
                            onClick={() =>
                                window.location.assign(
                                    download.url({ query: table.query }),
                                )
                            }
                        >
                            Ekspor Excel
                        </Button>
                    )
                }
            />
            {editing && (
                <EditDialog
                    participant={editing}
                    examOptions={examOptions}
                    classOptions={classOptions}
                    onClose={() => setEditing(null)}
                />
            )}
        </AdminLayout>
    );
}

function EditDialog({
    participant,
    examOptions,
    classOptions,
    onClose,
}: {
    participant: Participant;
    examOptions: Option[];
    classOptions: Option[];
    onClose: () => void;
}) {
    // Some old accounts have an exam type that no longer exists. Leave the
    // field empty then, so saving does not quietly pick the first option.
    const known = (options: Option[], value: string) =>
        options.some((option) => option.value === value) ? value : '';

    const form = useForm({
        name: participant.name,
        institution: participant.institution,
        examId: known(examOptions, participant.examId),
        classId: known(classOptions, participant.classId),
    });

    const selects = [
        { key: 'examId', label: 'Jenis Ujian', options: examOptions },
        { key: 'classId', label: 'Kelas', options: classOptions },
    ] as const;

    return (
        <Dialog label={`Ubah peserta ${participant.uid}`} onClose={onClose}>
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.patch(update.url(participant.uid), {
                        preserveScroll: true,
                        preserveState: true,
                        onSuccess: () => {
                            onClose();
                            toast('Data peserta disimpan.');
                        },
                    });
                }}
                className="space-y-5"
            >
                <p className="text-xs text-slate-500">
                    User ID {participant.userId}, {participant.uid}
                </p>
                <FormField label="Nama" error={form.errors.name}>
                    <input
                        type="text"
                        value={form.data.name}
                        onChange={(event) =>
                            form.setData('name', event.target.value)
                        }
                        required
                        maxLength={50}
                        className={fieldClass}
                    />
                </FormField>
                <FormField label="Institusi" error={form.errors.institution}>
                    <input
                        type="text"
                        value={form.data.institution}
                        onChange={(event) =>
                            form.setData('institution', event.target.value)
                        }
                        maxLength={50}
                        className={fieldClass}
                    />
                </FormField>
                {selects.map((select) => (
                    <FormField
                        key={select.key}
                        label={select.label}
                        error={form.errors[select.key]}
                    >
                        <select
                            value={form.data[select.key]}
                            onChange={(event) =>
                                form.setData(select.key, event.target.value)
                            }
                            required
                            className={fieldClass}
                        >
                            <option value="" disabled>
                                Pilih {select.label}
                            </option>
                            {select.options.map((option) => (
                                <option key={option.value} value={option.value}>
                                    {option.label}
                                </option>
                            ))}
                        </select>
                    </FormField>
                ))}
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
