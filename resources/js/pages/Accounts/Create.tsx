import { Link, useForm } from '@inertiajs/react';
import { Errors, Field } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';
import { roles, type Student, type Trainer, type User } from '@/types/personal';

export default function Create({ trainers, students }: { trainers: Trainer[]; students: Student[] }) {
    const form = useForm({
        name: '',
        email: '',
        username: '',
        password: '',
        role: 'treinador' as User['role'],
        trainer_id: '',
        student_id: '',
        trainer_ids: [] as string[],
    });
    return (
        <AppLayout title="Nova conta de acesso" description="Cada pessoa com o acesso certo ao seu espaço.">
            <div className="panel form-panel">
                <form
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.transform((data) => ({
                            ...data,
                            trainer_id: data.role === 'treinador' ? data.trainer_id : null,
                            student_id: data.role === 'estudante' ? data.student_id : null,
                            trainer_ids: data.role === 'apoio' ? data.trainer_ids : [],
                        }));
                        form.post('/accounts', { onSuccess: () => form.reset('password') });
                    }}
                >
                    <div className="form-section">
                        <span className="badge">PERFIL E VÍNCULO</span>
                        <Errors errors={form.errors} />
                        <Field label="Perfil de acesso" error={form.errors.role}>
                            <select
                                value={form.data.role}
                                onChange={(e) => form.setData('role', e.target.value as User['role'])}
                            >
                                {Object.entries(roles).map(([value, label]) => (
                                    <option key={value} value={value}>
                                        {label}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        {form.data.role === 'treinador' && (
                            <Field
                                label="Treinador"
                                error={form.errors.trainer_id}
                                hint="Cadastre o profissional antes de criar a conta."
                            >
                                <select
                                    required
                                    value={form.data.trainer_id}
                                    onChange={(e) => {
                                        const trainer = trainers.find((t) => t.id === e.target.value);
                                        form.setData({
                                            ...form.data,
                                            trainer_id: e.target.value,
                                            name: trainer?.name ?? '',
                                            email: trainer?.email ?? '',
                                        });
                                    }}
                                >
                                    <option value="">Selecione o treinador</option>
                                    {trainers.map((trainer) => (
                                        <option key={trainer.id} value={trainer.id}>
                                            {trainer.name}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                        )}
                        {form.data.role === 'estudante' && (
                            <Field
                                label="Aluno"
                                error={form.errors.student_id}
                                hint="Cadastre o aluno antes de criar a conta."
                            >
                                <select
                                    required
                                    value={form.data.student_id}
                                    onChange={(e) => {
                                        const student = students.find((s) => s.id === e.target.value);
                                        form.setData({
                                            ...form.data,
                                            student_id: e.target.value,
                                            name: student?.name ?? '',
                                            email: student?.email ?? '',
                                        });
                                    }}
                                >
                                    <option value="">Selecione o aluno</option>
                                    {students.map((student) => (
                                        <option key={student.id} value={student.id}>
                                            {student.name}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                        )}
                        {form.data.role === 'apoio' && (
                            <fieldset className="checkbox-group">
                                <legend>Treinadores atendidos</legend>
                                {trainers.length === 0 && <p>Cadastre um treinador primeiro.</p>}
                                {trainers.map((trainer) => (
                                    <label key={trainer.id} className="checkbox-line">
                                        <input
                                            type="checkbox"
                                            checked={form.data.trainer_ids.includes(trainer.id)}
                                            onChange={(e) =>
                                                form.setData(
                                                    'trainer_ids',
                                                    e.target.checked
                                                        ? [...form.data.trainer_ids, trainer.id]
                                                        : form.data.trainer_ids.filter((id) => id !== trainer.id),
                                                )
                                            }
                                        />
                                        {trainer.name}
                                    </label>
                                ))}
                            </fieldset>
                        )}
                    </div>
                    <div className="form-section">
                        <span className="badge">DADOS DE ACESSO</span>
                        <div className="form-grid">
                            <Field label="Nome completo" error={form.errors.name}>
                                <input
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    required
                                    maxLength={255}
                                />
                            </Field>
                            <Field label="E-mail" error={form.errors.email}>
                                <input
                                    type="email"
                                    value={form.data.email}
                                    onChange={(e) => form.setData('email', e.target.value)}
                                    required
                                    maxLength={255}
                                />
                            </Field>
                            <Field
                                label="Nome de usuário"
                                error={form.errors.username}
                                hint="Use letras minúsculas, números, ponto, hífen ou sublinhado."
                            >
                                <input
                                    value={form.data.username}
                                    onChange={(e) => form.setData('username', e.target.value)}
                                    autoComplete="off"
                                    required
                                    maxLength={128}
                                />
                            </Field>
                            <Field
                                label="Senha inicial"
                                error={form.errors.password}
                                hint="Pelo menos 15 caracteres. Compartilhe diretamente com a pessoa."
                            >
                                <input
                                    type="password"
                                    value={form.data.password}
                                    onChange={(e) => form.setData('password', e.target.value)}
                                    autoComplete="new-password"
                                    required
                                    minLength={15}
                                />
                            </Field>
                        </div>
                    </div>
                    <div className="form-actions">
                        <Link className="button secondary" href="/accounts">
                            Voltar
                        </Link>
                        <button className="button primary" disabled={form.processing}>
                            {form.processing ? 'Criando…' : 'Criar conta'} ↗
                        </button>
                    </div>
                </form>
            </div>
        </AppLayout>
    );
}
