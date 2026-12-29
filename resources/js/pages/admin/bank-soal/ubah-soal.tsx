import { update } from '@/actions/App/Http/Controllers/Admin/SoalController';
import QuestionForm from '@/components/admin/question-form';
import type { QuestionFields } from '@/components/admin/question-form';
import { PageIntro } from '@/components/admin/ui';
import AdminLayout from '@/layouts/admin-layout';
import admin from '@/routes/admin';

export default function UbahSoal({
    code,
    question,
    query,
}: {
    code: string;
    question: QuestionFields;
    query: Record<string, string>;
}) {
    return (
        <AdminLayout title={`Ubah Soal ${code}`}>
            <PageIntro description="Perubahan berlaku di semua paket yang memakai soal ini. Mengganti kunci juga mengubah nilai ujian yang sudah selesai." />
            <QuestionForm
                action={update(code, { query })}
                cancelUrl={admin.dataSoal.url({ query })}
                question={question}
            />
        </AdminLayout>
    );
}
