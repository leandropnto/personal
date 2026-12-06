import { Form as InertiaForm, Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Field } from '@/components/Fields';
import TrainerAvatar from '@/components/TrainerAvatar';
import AppLayout from '@/layouts/AppLayout';
import type { Trainer } from '@/types/personal';

export default function Form({ trainer }: { trainer: Trainer | null }) {
    const fileInput = useRef<HTMLInputElement>(null);
    const [preview, setPreview] = useState<string | null>(null);
    const [removePhoto, setRemovePhoto] = useState(false);

    useEffect(
        () => () => {
            if (preview) URL.revokeObjectURL(preview);
        },
        [preview],
    );

    return (
        <AppLayout title={trainer ? 'Editar treinador' : 'Novo treinador'} description="O começo de uma nova conexão.">
            <div className="panel form-panel">
                <InertiaForm
                    action={trainer ? `/trainers/${encodeURIComponent(trainer.id)}` : '/trainers'}
                    method={trainer ? 'put' : 'post'}
                    encType="multipart/form-data"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="form-section">
                                <span className="badge">FOTO DO PROFISSIONAL</span>
                                <div className="trainer-photo-field">
                                    <TrainerAvatar
                                        name={trainer?.name ?? 'Novo treinador'}
                                        photoURL={removePhoto ? null : (preview ?? trainer?.photo_url ?? null)}
                                        className="trainer-photo-preview"
                                    />
                                    <div>
                                        <Field
                                            label="Foto (opcional)"
                                            error={errors.photo}
                                            hint="JPG, PNG ou WebP. Até 2 MB."
                                        >
                                            <input
                                                ref={fileInput}
                                                type="file"
                                                name="photo"
                                                accept="image/jpeg,image/png,image/webp"
                                                onChange={(event) => {
                                                    const photo = event.target.files?.[0];
                                                    setPreview(photo ? URL.createObjectURL(photo) : null);
                                                    setRemovePhoto(false);
                                                }}
                                            />
                                        </Field>
                                        {trainer?.photo_url && (
                                            <label className="checkbox-line trainer-photo-remove">
                                                <input
                                                    type="checkbox"
                                                    name="remove_photo"
                                                    value="1"
                                                    checked={removePhoto}
                                                    onChange={(event) => {
                                                        setRemovePhoto(event.target.checked);
                                                        setPreview(null);
                                                        if (fileInput.current) fileInput.current.value = '';
                                                    }}
                                                />
                                                Remover foto atual
                                            </label>
                                        )}
                                    </div>
                                </div>
                            </div>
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
