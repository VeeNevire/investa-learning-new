import { router, useForm } from '@inertiajs/react';
import { attach } from '@/actions/App/Http/Controllers/Admin/SoalController';
import { Mono, QuestionText } from '@/components/admin/cells';
import DataTable from '@/components/admin/data-table';
import type { Column } from '@/components/admin/data-table';
import type { ServerTable } from '@/components/admin/types';
import {
    Button,
    fieldClass,
    FormField,
    PageIntro,
    toast,
} from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';
import admin from '@/routes/admin';

type Question = { code: string; staticCode: string; text: string };

// Picks questions for one package. The choice is kept while searching,
// sorting and changing pages.
export default function PilihSoal({
    kind,
    package: target,
    packageName,
    minutes,
    table,
    groupOptions,
}: {
    kind: 'latihan' | 'tryout';
    package: { pelajaran: string; jenis: string; kelas: string };
    packageName: string;
    minutes: number | null;
    table: ServerTable<Question>;
    groupOptions: string[];
}) {
    const form = useForm<{ codes: string[]; minutes: string }>({
        codes: [],
        minutes: minutes?.toString() ?? '',
    });
    const { codes } = form.data;
    const list = kind === 'latihan' ? admin.soalLatihan : admin.soalTryout;

    const columns: Column<Question>[] = [
        {
            label: 'Pilih',
            render: (row) => (
                <input
                    type="checkbox"
                    aria-label={`Pilih soal ${row.code}`}
                    checked={codes.includes(row.code)}
                    onChange={(event) =>
                        form.setData(
                            'codes',
                            event.target.checked
                                ? [...codes, row.code]
                                : codes.filter((code) => code !== row.code),
                        )
                    }
                    className="h-4 w-4 accent-brand"
                />
            ),
        },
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
    ];

    return (
        <AdminLayout
            title={`Tambah Soal ${kind === 'latihan' ? 'Latihan' : 'Tryout'}`}
        >
            <PageIntro
                description={`Centang soal untuk paket ${packageName}. Soal yang sudah ada di paket tidak ditampilkan.`}
            />
            <DataTable
                title="Bank soal"
                table={table}
                columns={columns}
                rowKey={(row) => row.code}
                search
                filters={[
                    {
                        key: 'group',
                        label: 'Kelompok Soal',
                        options: groupOptions.map((group) => ({
                            value: group,
                            label: group,
                        })),
                    },
                ]}
            />
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.submit('post', attach.url(kind, { query: target }), {
                        onSuccess: () =>
                            toast(`${codes.length} soal ditambahkan ke paket.`),
                        onError: (errors) =>
                            toast(Object.values(errors)[0] ?? ''),
                    });
                }}
                className="sticky bottom-4 z-10 mt-4 flex flex-wrap items-end gap-3 rounded-2xl border border-line bg-white p-4 shadow-floating"
            >
                <FormField label="Waktu paket (menit)" className="w-44">
                    <input
                        type="number"
                        required
                        min={1}
                        max={999}
                        readOnly={minutes !== null}
                        value={form.data.minutes}
                        onChange={(event) =>
                            form.setData('minutes', event.target.value)
                        }
                        className={fieldClass}
                    />
                </FormField>
                <button
                    type="submit"
                    disabled={form.processing || codes.length === 0}
                    className="rounded-xl bg-brand px-5 py-2.5 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60"
                >
                    Tambahkan {codes.length} soal
                </button>
                <Button
                    variant="secondary"
                    className="py-2.5"
                    onClick={() => router.visit(list.url({ query: target }))}
                >
                    Batal
                </Button>
            </form>
        </AdminLayout>
    );
}
