import { Link, useForm } from '@inertiajs/react';
import { Errors, Field } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';

export default function Create() {
    const form = useForm({
        name: '',
        email: '',
        phone: '',
        sex: '',
        birth_date: '',
        weight_grams: 0,
        height_millimeters: 0,
        notes: '',
        weight: '',
        height: '',
    });
    return (
        <AppLayout title="Novo aluno" description="Um cadastro para começar a acompanhar a evolução.">
            <div className="panel form-panel">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.transform((data) => ({
                            name: data.name,
                            email: data.email,
                            phone: data.phone,
                            sex: data.sex,
                            birth_date: data.birth_date,
                            weight_grams: Math.round(Number(data.weight) * 1000),
                            height_millimeters: Math.round(Number(data.height) * 10),
                            notes: data.notes,
                        }));
                        form.post('/students');
                    }}
                >
                    <div className="form-section">
                        <span className="badge">INFORMAÇÕES PESSOAIS</span>
                        <Errors errors={form.errors} />
                        <div className="form-grid">
                            <Field label="Nome completo" error={form.errors.name}>
                                <input
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    autoComplete="name"
                                    required
                                    maxLength={255}
                                />
                            </Field>
                            <Field label="E-mail" error={form.errors.email}>
                                <input
                                    type="email"
                                    value={form.data.email}
                                    onChange={(e) => form.setData('email', e.target.value)}
                                    autoComplete="email"
                                    required
                                    maxLength={255}
                                />
                            </Field>
                            <Field label="Telefone" error={form.errors.phone}>
                                <input
                                    type="tel"
                                    value={form.data.phone}
                                    onChange={(e) => form.setData('phone', e.target.value)}
                                    autoComplete="tel"
                                    required
                                    maxLength={255}
                                />
                            </Field>
                            <Field label="Data de nascimento" error={form.errors.birth_date}>
                                <input
                                    type="date"
                                    value={form.data.birth_date}
                                    onChange={(e) => form.setData('birth_date', e.target.value)}
                                    required
                                />
                            </Field>
                            <Field label="Sexo" error={form.errors.sex}>
                                <select
                                    value={form.data.sex}
                                    onChange={(e) => form.setData('sex', e.target.value)}
                                    required
                                >
                                    <option value="">Selecione</option>
                                    <option value="feminino">Feminino</option>
                                    <option value="masculino">Masculino</option>
                                </select>
                            </Field>
                        </div>
                    </div>
                    <div className="form-section">
                        <span className="badge">PONTO DE PARTIDA</span>
                        <div className="form-grid">
                            <Field label="Peso (kg)" error={form.errors.weight_grams}>
                                <input
                                    type="number"
                                    min="0.001"
                                    step="0.001"
                                    value={form.data.weight}
                                    onChange={(e) => form.setData('weight', e.target.value)}
                                    required
                                    placeholder="Ex.: 65,5"
                                />
                            </Field>
                            <Field label="Altura (cm)" error={form.errors.height_millimeters}>
                                <input
                                    type="number"
                                    min="0.1"
                                    step="0.1"
                                    value={form.data.height}
                                    onChange={(e) => form.setData('height', e.target.value)}
                                    required
                                    placeholder="Ex.: 170"
                                />
                            </Field>
                        </div>
                        <Field label="Observações" error={form.errors.notes} hint="Até 2.048 caracteres.">
                            <textarea
                                value={form.data.notes}
                                onChange={(e) => form.setData('notes', e.target.value)}
                                rows={4}
                                maxLength={2048}
                                required
                                placeholder="Informações para o acompanhamento do aluno."
                            />
                        </Field>
                    </div>
                    <div className="form-actions">
                        <Link className="button secondary" href="/students">
                            Voltar
                        </Link>
                        <button className="button primary" disabled={form.processing}>
                            {form.processing ? 'Salvando…' : 'Cadastrar aluno'} ↗
                        </button>
                    </div>
                </form>
            </div>
        </AppLayout>
    );
}
