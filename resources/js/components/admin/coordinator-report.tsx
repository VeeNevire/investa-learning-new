import { router } from '@inertiajs/react';
import { Strong } from '@/components/admin/cells';
import DataTable from '@/components/admin/data-table';
import type { Column, TableFilter } from '@/components/admin/data-table';
import type { Option, ServerTable } from '@/components/admin/types';
import { Card, fieldClass, FormField, PageIntro } from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';

export type CoordinatorReportProps<T> = {
    coordinatorOptions: Option[];
    selected: string;
    // Null until a coordinator is chosen.
    table: (ServerTable<T> & { topics: string[] }) | null;
    // Excel export of the old site.
    reportUrl: string;
};

// The name stays visible while the topic columns scroll sideways.
export const nameColumn: Column<{ name: string }> = {
    label: 'Nama Peserta',
    sort: 'name',
    render: (row) => <Strong>{row.name}</Strong>,
    className: 'sticky left-0 min-w-44 bg-white',
};

export const topicColumns = (
    topics: string[],
): Column<{ scores: number[]; total: number }>[] => [
    {
        label: 'Total',
        sort: 'total',
        render: (row) => (
            <span className="font-bold text-ink tabular-nums">{row.total}</span>
        ),
    },
    ...topics.map((topic, index) => ({
        label: topic,
        sort: `scores.${index}`,
        render: (row: { scores: number[] }) => (
            <span className="tabular-nums">{row.scores[index]}</span>
        ),
    })),
];

export default function CoordinatorReport<T>({
    title,
    description,
    coordinatorOptions,
    selected,
    table,
    reportUrl,
    columns,
    rowKey,
    filters,
}: CoordinatorReportProps<T> & {
    title: string;
    description: string;
    columns: Column<T>[];
    rowKey: (row: T) => string;
    filters?: TableFilter[];
}) {
    return (
        <AdminLayout title={title}>
            <PageIntro
                description={description}
                actions={
                    <a
                        href={reportUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-xs font-semibold text-brand hover:text-brand-hover"
                    >
                        Laporan Excel situs lama
                    </a>
                }
            />
            <div className="space-y-6">
                <Card>
                    <FormField label="Koordinator" className="max-w-md">
                        <select
                            value={selected}
                            onChange={(event) =>
                                router.get(
                                    window.location.pathname,
                                    event.target.value
                                        ? { koordinator: event.target.value }
                                        : {},
                                    { preserveScroll: true, replace: true },
                                )
                            }
                            className={fieldClass}
                        >
                            {coordinatorOptions.length !== 1 && (
                                <option value="">Pilih koordinator</option>
                            )}
                            {coordinatorOptions.map((option) => (
                                <option key={option.value} value={option.value}>
                                    {option.label}
                                </option>
                            ))}
                        </select>
                    </FormField>
                </Card>

                {table ? (
                    <DataTable
                        table={table}
                        columns={columns}
                        rowKey={rowKey}
                        search
                        filters={filters}
                    />
                ) : (
                    <Card>
                        <p className="py-8 text-center text-sm text-slate-500">
                            Pilih koordinator untuk melihat pesertanya.
                        </p>
                    </Card>
                )}
            </div>
        </AdminLayout>
    );
}
