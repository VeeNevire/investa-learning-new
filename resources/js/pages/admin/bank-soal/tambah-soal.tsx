import { store } from '@/actions/App/Http/Controllers/Admin/SoalController';
import QuestionForm from '@/components/admin/question-form';
import { PageIntro } from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';
import admin from '@/routes/admin';

export default function TambahSoal() {
    return (
        <AdminLayout title="Tambah Soal">
            <PageIntro description="Tambahkan soal baru ke bank soal. Supaya muncul di ujian, masukkan soalnya ke paket lewat Soal Latihan atau Soal Tryout." />
            <QuestionForm action={store()} cancelUrl={admin.dataSoal.url()} />
        </AdminLayout>
    );
}
