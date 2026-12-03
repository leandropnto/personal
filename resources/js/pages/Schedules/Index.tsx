import { Link } from '@inertiajs/react';
import { useState } from 'react';
import { Empty, Field } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';
import type { Trainer } from '@/types/personal';

export default function Index({
    trainers,
    today,
    selectedTrainer,
}: {
    trainers: Trainer[];
    today: string;
    selectedTrainer: string;
}) {
    const [trainer, setTrainer] = useState(trainers.find((t) => t.id === selectedTrainer)?.id ?? trainers[0]?.id ?? '');
    const [date, setDate] = useState(today);
    return (
        <AppLayout title="Agenda" description="Um dia bem organizado dá espaço a novos encontros.">
            <section className="panel schedule-picker">
                <div>
                    <span className="badge">PLANEJE O PRÓXIMO ENCONTRO</span>
                    <h2>Qual dia vamos movimentar?</h2>
                    <p>
                        Escolha o profissional e a data para consultar a jornada, os serviços e os horários disponíveis.
                    </p>
                </div>
                {trainers.length === 0 ? (
                    <Empty title="Nenhum treinador disponível.">
                        Os treinadores vinculados à sua conta aparecerão aqui.
                    </Empty>
                ) : (
                    <div className="picker-fields">
                        <Field label="Treinador">
                            <select value={trainer} onChange={(e) => setTrainer(e.target.value)}>
                                {trainers.map((t) => (
                                    <option key={t.id} value={t.id}>
                                        {t.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Data">
                            <input type="date" required value={date} onChange={(e) => setDate(e.target.value)} />
                        </Field>
                        {date && trainer && (
                            <Link
                                className="button primary"
                                href={`/trainers/${encodeURIComponent(trainer)}/schedule/${date}`}
                            >
                                Abrir agenda ↗
                            </Link>
                        )}
                    </div>
                )}
            </section>
        </AppLayout>
    );
}
