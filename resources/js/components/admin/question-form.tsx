import { router, useForm } from '@inertiajs/react';
import {
    Button,
    Card,
    fieldClass,
    FormField,
    toast,
} from '@/components/admin/ui';

export type QuestionFields = {
    staticCode: string;
    text: string;
    a: string;
    b: string;
    c: string;
    d: string;
    e: string;
    answer: string;
    solution: string;
    note: string;
};

const choices = ['a', 'b', 'c', 'd', 'e'] as const;

const empty: QuestionFields = {
    staticCode: '',
    text: '',
    a: '',
    b: '',
    c: '',
    d: '',
    e: '',
    answer: 'A',
    solution: '',
    note: '',
};

// Used to add and to change a question. `action` comes from Wayfinder.
export default function QuestionForm({
    action,
    cancelUrl,
    question = empty,
}: {
    action: { url: string; method: 'post' | 'put' };
    cancelUrl: string;
    question?: QuestionFields;
}) {
    const form = useForm(question);

    const field = (name: keyof QuestionFields) => ({
        value: form.data[name],
        onChange: (event: { target: { value: string } }) =>
            form.setData(name, event.target.value),
        'aria-invalid': form.errors[name] ? true : undefined,
        className: fieldClass,
    });

    return (
        <Card className="max-w-3xl">
            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.submit(action.method, action.url, {
                        onSuccess: () => toast('Soal disimpan.'),
                    });
                }}
                className="space-y-5"
            >
                <FormField
                    label="Kode Statis"
                    hint="3 huruf kelompok soal diikuti nomor, contoh: AKF118."
                    error={form.errors.staticCode}
                >
                    <input
                        type="text"
                        required
                        minLength={3}
                        maxLength={6}
                        {...field('staticCode')}
                    />
                </FormField>
                <FormField
                    label="Soal"
                    hint="Boleh memakai HTML, contoh: <b>tebal</b>."
                    error={form.errors.text}
                >
                    <textarea
                        rows={6}
                        required
                        placeholder="Tulis pertanyaan"
                        {...field('text')}
                    />
                </FormField>
                <div className="grid gap-4 sm:grid-cols-2">
                    {choices.map((choice) => (
                        <FormField
                            key={choice}
                            label={`Jawaban ${choice.toUpperCase()}`}
                            error={form.errors[choice]}
                        >
                            <input
                                type="text"
                                required={
                                    choice === 'a' ||
                                    choice === 'b' ||
                                    form.data.answer === choice.toUpperCase()
                                }
                                maxLength={500}
                                {...field(choice)}
                            />
                        </FormField>
                    ))}
                    <FormField label="Kunci Jawaban" error={form.errors.answer}>
                        <select {...field('answer')}>
                            {choices.map((choice) => (
                                <option key={choice}>
                                    {choice.toUpperCase()}
                                </option>
                            ))}
                        </select>
                    </FormField>
                </div>
                <FormField
                    label="Solusi / Pembahasan"
                    error={form.errors.solution}
                >
                    <textarea rows={4} {...field('solution')} />
                </FormField>
                <FormField
                    label="Keterangan"
                    hint="Contoh: BUKU 1."
                    error={form.errors.note}
                >
                    <input type="text" maxLength={100} {...field('note')} />
                </FormField>
                <div className="flex gap-2">
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="rounded-xl bg-brand px-5 py-2.5 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60"
                    >
                        Simpan Soal
                    </button>
                    <Button
                        variant="secondary"
                        onClick={() => router.visit(cancelUrl)}
                    >
                        Batal
                    </Button>
                </div>
            </form>
        </Card>
    );
}
