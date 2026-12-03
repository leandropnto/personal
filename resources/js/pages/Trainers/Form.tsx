import { Form as InertiaForm, Link } from '@inertiajs/react';
import { Field } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';
import type { Trainer } from '@/types/personal';

export default function Form({ trainer }: { trainer: Trainer | null }) {
    return (
        <AppLayout title={trainer ? 'Editar treinador' : 'Novo treinador'} description="O começo de uma nova conexão.">
            <div className="panel form-panel">
                <InertiaForm
                    action={trainer ? `/trainers/${encodeURIComponent(trainer.id)}` : '/trainers'}
                    method={trainer ? 'put' : 'post'}
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="form-section">
                                <span className="badge">DADOS DO PROFISSIONAL</span>
                                <div className="form-grid">
                                    <Field label="Nome completo" error={errors.name}>
                                        <input
                                            name="name"
                                            defaultValue={trainer?.name}
                                            autoComplete="name"
                                            required
                                            maxLength={255}
                                        />
                                    </Field>
                                    <Field label="E-mail" error={errors.email}>
                                        <input
                                            name="email"
                                            type="email"
                                            defaultValue={trainer?.email}
                                            autoComplete="email"
                                            required
                                            maxLength={255}
                                        />
                                    </Field>
                                    <Field label="Telefone (opcional)" error={errors.phone}>
                                        <input
                                            name="phone"
                                            type="tel"
                                            defaultValue={trainer?.phone ?? ''}
                                            autoComplete="tel"
                                            maxLength={255}
                                        />
                                    </Field>
                                </div>
                            </div>
                            <p className="subtle-note">
                                O cadastro do profissional é independente da conta de acesso. Você pode criar o login
                                depois, em Contas de acesso.
                            </p>
                            <div className="form-actions">
                                <Link className="button secondary" href="/trainers">
                                    Voltar
                                </Link>
                                <button className="button primary" disabled={processing}>
                                    {processing ? 'Salvando…' : 'Salvar treinador'} ↗
                                </button>
                            </div>
                        </>
                    )}
                </InertiaForm>
            </div>
        </AppLayout>
    );
}
