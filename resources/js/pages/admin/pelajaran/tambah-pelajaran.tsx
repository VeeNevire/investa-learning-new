import { router, useForm } from '@inertiajs/react';
import { store } from '@/actions/App/Http/Controllers/Admin/PelajaranController';
import {
    Button,
    Card,
    fieldClass,
    FormField,
    PageIntro,
    toast,
} from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';
import admin from '@/routes/admin';

export default function TambahPelajaran({ nextCode }: { nextCode: string }) {
    const form = useForm({ name: '' });

    return (
        <AdminLayout title="Tambah Pelajaran">
            <PageIntro description="Tambahkan mata pelajaran baru. Pelajaran baru berstatus nonaktif sampai diaktifkan di Data Pelajaran." />
            <Card className="max-w-2xl">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.post(store.url(), {
                            onSuccess: () => toast('Pelajaran disimpan.'),
                        });
                    }}
                    className="space-y-5"
                >
                    <FormField
                        label="Kode Pelajaran"
                        hint="Kode berikutnya dari server."
                    >
                        <input
                            type="text"
                            value={nextCode}
                            readOnly
                            className={`${fieldClass} bg-slate-50 font-mono`}
                        />
                    </FormField>
                    <FormField label="Nama Pelajaran" error={form.errors.name}>
                        <input
                            type="text"
                            value={form.data.name}
                            onChange={(event) =>
                                form.setData('name', event.target.value)
                            }
                            required
                            maxLength={100}
                            aria-invalid={form.errors.name ? true : undefined}
                            placeholder="Contoh: TryOut WPPE-A-04"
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
                        <Button
                            variant="secondary"
                            onClick={() =>
                                router.visit(admin.dataPelajaran.url())
                            }
                        >
                            Batal
                        </Button>
                    </div>
                </form>
            </Card>
        </AdminLayout>
    );
}
