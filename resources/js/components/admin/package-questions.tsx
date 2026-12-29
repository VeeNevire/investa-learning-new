import { router } from '@inertiajs/react';
import {
    choose as pickQuestions,
    detach,
} from '@/actions/App/Http/Controllers/Admin/SoalController';
import { Mono, QuestionText } from '@/components/admin/cells';
import DataTable from '@/components/admin/data-table';
import type { Column } from '@/components/admin/data-table';
import type { Option, ServerTable } from '@/components/admin/types';
import {
    Badge,
    Button,
    Card,
    fieldClass,
    FormField,
    toast,
    useCanEdit,
} from '@/components/admin/ui';

export type PackageQuestion = {
    // Key of the question inside this package.
    entry: string;
    code: string;
    staticCode: string;
    order: number;
    text: string;
    answer: string;
    minutes: number;
};

type Selected = { pelajaran: string; jenis: string; kelas: string };

const columns: Column<PackageQuestion>[] = [
    { label: 'No Urut', sort: 'order', render: (row) => row.order },
    {
        label: 'Kd Soal',
        sort: 'code',
        render: (row) => <Mono>{row.code}</Mono>,
    },
    {
        label: 'Kd Statis',
        sort: 'staticCode',
        render: (row) => <Mono>{row.staticCode}</Mono>,
    },
    {
        label: 'Soal',
        sort: 'text',
        render: (row) => <QuestionText>{row.text}</QuestionText>,
    },
    {
        label: 'Kunci',
        sort: 'answer',
        render: (row) => <Badge tone="brand">{row.answer}</Badge>,
    },
];

// Questions in one practice or TryOut package. The backend needs subject,
// exam type and class together before it returns anything.
export default function PackageQuestions({
    kind,
    selected,
    table,
    subjectOptions,
    examOptions,
    classOptions,
}: {
    kind: 'Latihan' | 'Tryout';
    selected: Selected;
    table: ServerTable<PackageQuestion> | null;
    subjectOptions: Option[];
    examOptions: Option[];
    classOptions: Option[];
}) {
    const canEdit = useCanEdit();
    const slug = kind === 'Latihan' ? 'latihan' : 'tryout';

    const remove = (question: PackageQuestion) => {
        if (
            !window.confirm(
                `Keluarkan soal ${question.code} dari paket ini? Soalnya tetap ada di bank soal.`,
            )
        ) {
            return;
        }

        router.delete(
            detach.url({
                kind: slug,
                entry: question.entry,
                code: question.code,
            }),
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: () =>
                    toast(`Soal ${question.code} dikeluarkan dari paket.`),
                onError: (errors) => toast(errors.delete),
            },
        );
    };

    const menu: Column<PackageQuestion> = {
        label: 'Pilihan',
        render: (row) => (
            <Button variant="danger" onClick={() => remove(row)}>
                Hapus
            </Button>
        ),
    };

    const choose = (key: keyof Selected, value: string) =>
        router.get(
            window.location.pathname,
            Object.fromEntries(
                Object.entries({ ...selected, [key]: value }).filter(
                    ([, entry]) => entry !== '',
                ),
            ),
            { preserveState: true, preserveScroll: true, replace: true },
        );

    const selects: {
        key: keyof Selected;
        label: string;
        options: Option[];
    }[] = [
        { key: 'pelajaran', label: 'Pelajaran', options: subjectOptions },
        { key: 'jenis', label: 'Jenis Ujian', options: examOptions },
        { key: 'kelas', label: 'Kelas', options: classOptions },
    ];

    return (
        <div className="space-y-6">
            <Card>
                <div className="grid gap-4 sm:grid-cols-3">
                    {selects.map((select) => (
                        <FormField key={select.key} label={select.label}>
                            <select
                                value={selected[select.key]}
                                onChange={(event) =>
                                    choose(select.key, event.target.value)
                                }
                                className={fieldClass}
                            >
                                <option value="">Pilih {select.label}</option>
                                {select.options.map((option) => (
                                    <option
                                        key={option.value}
                                        value={option.value}
                                    >
                                        {option.label}
                                    </option>
                                ))}
                            </select>
                        </FormField>
                    ))}
                </div>
            </Card>

            {table ? (
                <DataTable
                    title={`Soal ${kind.toLowerCase()} di paket ini`}
                    table={table}
                    columns={canEdit ? [...columns, menu] : columns}
                    rowKey={(row) => row.entry}
                    search
                    emptyText="Paket ini belum berisi soal."
                    actions={
                        canEdit && (
                            <Button
                                icon="plus"
                                onClick={() =>
                                    router.visit(
                                        pickQuestions.url(slug, {
                                            query: selected,
                                        }),
                                    )
                                }
                            >
                                Tambah Soal {kind}
                            </Button>
                        )
                    }
                />
            ) : (
                <Card>
                    <p className="py-8 text-center text-sm text-slate-500">
                        Pilih pelajaran, jenis ujian, dan kelas untuk melihat
                        soalnya.
                    </p>
                </Card>
            )}
        </div>
    );
}
