import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Empty, Errors, Field } from '@/components/Fields';
import TrainerAvatar from '@/components/TrainerAvatar';
import AppLayout from '@/layouts/AppLayout';
import {
    clock,
    formatDate,
    type Booking,
    type Offering,
    type SharedProps,
    type Student,
    type Trainer,
} from '@/types/personal';

interface Day {
    id: number;
    start_minute: number;
    end_minute: number;
}
interface Slot {
    start: string;
    end: string;
}
interface Props {
    trainer: Trainer;
    date: string;
    day: Day | null;
    offerings: Offering[];
    bookings: Booking[];
    availability: Record<string, Slot[]>;
    canManage: boolean;
    canBook: boolean;
    students: Student[];
    studentNames: Record<string, string>;
}

export default function Show(props: Props) {
    const { trainer, date, day, offerings, bookings, availability, canManage, canBook, students, studentNames } = props;
    const [editing, setEditing] = useState(false);
    const base = `/trainers/${encodeURIComponent(trainer.id)}/schedule/${date}`;
    const admin = usePage<SharedProps>().props.auth.user?.role === 'administrador';
    return (
        <AppLayout
            title={trainer.name}
            description="Agenda de atendimentos"
            action={
                <div className="trainer-heading-actions">
                    <TrainerAvatar name={trainer.name} photoURL={trainer.photo_url} />
                    <Link href="/schedule" className="button secondary">
                        ← Outra agenda
                    </Link>
                </div>
            }
        >
            <div className="date-bar">
                <div>
                    <span className="badge">{day ? 'JORNADA CONFIGURADA' : 'DIA EM ABERTO'}</span>
                    <h2>{formatDate(date)}</h2>
                </div>
                <label className="date-control">
                    Mudar data
                    <input
                        aria-label="Mudar data da agenda"
                        type="date"
                        value={date}
                        onChange={(e) => {
                            if (e.target.value)
                                router.get(`/trainers/${encodeURIComponent(trainer.id)}/schedule/${e.target.value}`);
                        }}
                    />
                </label>
            </div>
            {canManage && (!day || editing) && (
                <DayEditor
                    key={`${day?.id ?? 'new'}-${date}`}
                    base={base}
                    day={day}
                    offerings={offerings}
                    onSaved={() => setEditing(false)}
                    onCancel={day ? () => setEditing(false) : undefined}
                />
            )}
            {!day && !canManage && (
                <div className="panel">
                    <Empty title="Um dia ainda sem atendimentos.">
                        O treinador ainda não configurou a jornada e os serviços desta data. Consulte outro dia.
                    </Empty>
                </div>
            )}
            {day && (
                <>
                    <div className="day-summary">
                        <div>
                            <span className="eyebrow">HORÁRIO DE ATENDIMENTO</span>
                            <strong>
                                {clock(day.start_minute)} <span>até</span> {clock(day.end_minute)}
                            </strong>
                        </div>
                        <div>
                            <span className="eyebrow">SERVIÇOS DO DIA</span>
                            <strong>{offerings.length.toString().padStart(2, '0')}</strong>
                        </div>
                        {canManage && (
                            <button className="button secondary" onClick={() => setEditing(!editing)}>
                                {editing ? 'Fechar edição' : 'Editar jornada'} ↗
                            </button>
                        )}
                    </div>
                    <div className="section-heading">
                        <h2>{canBook ? 'Reserve seu próximo encontro' : 'Serviços e disponibilidade'}</h2>
                        <span>INÍCIOS A CADA 15 MINUTOS</span>
                    </div>
                    {offerings.length === 0 ? (
                        <div className="panel">
                            <Empty title="Sem serviços para esta data.">
                                Adicione serviços na configuração da jornada para abrir os horários.
                            </Empty>
                        </div>
                    ) : (
                        <div className="service-grid">
                            {offerings.map((offering) => (
                                <ServiceCard
                                    key={`${date}-${offering.id}`}
                                    offering={offering}
                                    slots={availability[offering.service_id] ?? []}
                                    base={base}
                                    canBook={canBook}
                                    admin={admin}
                                    students={students}
                                />
                            ))}
                        </div>
                    )}
                    {canManage && (
                        <div className="panel bookings-panel">
                            <div className="panel-heading">
                                <h2>Encontros confirmados</h2>
                                <span className="badge">{bookings.length} RESERVAS</span>
                            </div>
                            {bookings.length === 0 ? (
                                <Empty title="Agenda pronta para novos encontros.">
                                    As reservas confirmadas aparecerão aqui.
                                </Empty>
                            ) : (
                                <div className="table-scroll">
                                    <table>
                                        <thead>
                                            <tr>
                                                <th>Horário</th>
                                                <th>Serviço</th>
                                                <th>Aluno</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {bookings.map((booking) => (
                                                <tr key={booking.id}>
                                                    <td>
                                                        <strong>
                                                            {clock(booking.start_minute)} – {clock(booking.end_minute)}
                                                        </strong>
                                                    </td>
                                                    <td>
                                                        {
                                                            offerings.find((o) => o.id === booking.offering_id)
                                                                ?.service_id
                                                        }
                                                    </td>
                                                    <td>{studentNames[booking.student_id] ?? 'Aluno cadastrado'}</td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            )}
                        </div>
                    )}
                </>
            )}
        </AppLayout>
    );
}

function DayEditor({
    base,
    day,
    offerings,
    onSaved,
    onCancel,
}: {
    base: string;
    day: Day | null;
    offerings: Offering[];
    onSaved: () => void;
    onCancel?: () => void;
}) {
    const form = useForm({
        start: day ? clock(day.start_minute) : '09:00',
        end: day ? clock(day.end_minute) : '19:00',
        services: offerings.map((o) => ({
            service_id: o.service_id,
            duration_minutes: o.duration_minutes,
            quantity: o.quantity,
        })),
    });
    return (
        <div className="panel day-editor">
            <div className="panel-heading">
                <h2>{day ? 'Editar jornada e serviços' : 'Preparar este dia'}</h2>
                <span className="badge">CONFIGURAÇÃO DIÁRIA</span>
            </div>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    if (day) form.put(base, { onSuccess: onSaved });
                    else form.post(base, { onSuccess: onSaved });
                }}
            >
                <Errors errors={form.errors} />
                <div className="form-grid">
                    <Field label="Início da jornada">
                        <input
                            type="time"
                            value={form.data.start}
                            onChange={(e) => form.setData('start', e.target.value)}
                            required
                        />
                    </Field>
                    <Field label="Fim da jornada" hint="Use 24:00 para encerrar à meia-noite.">
                        <input
                            value={form.data.end}
                            onChange={(e) => form.setData('end', e.target.value)}
                            required
                            placeholder="19:00"
                            pattern="([01][0-9]|2[0-3]):[0-5][0-9]|24:00"
                        />
                    </Field>
                </div>
                <div className="section-heading">
                    <h3>Serviços oferecidos</h3>
                    <button
                        className="text-link"
                        type="button"
                        onClick={() =>
                            form.setData('services', [
                                ...form.data.services,
                                { service_id: '', duration_minutes: 45, quantity: 4 },
                            ])
                        }
                    >
                        ＋ Adicionar serviço
                    </button>
                </div>
                {form.data.services.map((service, index) => (
                    <div className="service-inputs" key={index}>
                        <Field label="Serviço">
                            <input
                                aria-label={`Serviço ${index + 1}`}
                                value={service.service_id}
                                onChange={(e) =>
                                    form.setData(
                                        'services',
                                        form.data.services.map((s, i) =>
                                            i === index ? { ...s, service_id: e.target.value } : s,
                                        ),
                                    )
                                }
                                required
                                maxLength={255}
                                placeholder="Ex.: Musculação"
                            />
                        </Field>
                        <Field label="Duração (min)">
                            <input
                                type="number"
                                min="1"
                                max="1440"
                                value={service.duration_minutes}
                                onChange={(e) =>
                                    form.setData(
                                        'services',
                                        form.data.services.map((s, i) =>
                                            i === index ? { ...s, duration_minutes: Number(e.target.value) } : s,
                                        ),
                                    )
                                }
                                required
                            />
                        </Field>
                        <Field label="Vagas no dia">
                            <input
                                type="number"
                                min="1"
                                max="10000"
                                value={service.quantity}
                                onChange={(e) =>
                                    form.setData(
                                        'services',
                                        form.data.services.map((s, i) =>
                                            i === index ? { ...s, quantity: Number(e.target.value) } : s,
                                        ),
                                    )
                                }
                                required
                            />
                        </Field>
                        <button
                            type="button"
                            className="remove-service"
                            aria-label={`Remover serviço ${index + 1}`}
                            onClick={() =>
                                form.setData(
                                    'services',
                                    form.data.services.filter((_, i) => i !== index),
                                )
                            }
                        >
                            ×
                        </button>
                    </div>
                ))}
                <p className="subtle-note">
                    Cada vaga corresponde a uma sessão no dia. As reservas ocupam o horário do treinador, inclusive
                    entre serviços diferentes. Alterações preservam os encontros já confirmados.
                </p>
                <div className="form-actions">
                    {onCancel && (
                        <button type="button" className="button secondary" onClick={onCancel}>
                            Cancelar edição
                        </button>
                    )}
                    <button className="button primary" disabled={form.processing}>
                        {form.processing ? 'Salvando…' : 'Salvar agenda'} ↗
                    </button>
                </div>
            </form>
        </div>
    );
}

function ServiceCard({
    offering,
    slots,
    base,
    canBook,
    admin,
    students,
}: {
    offering: Offering;
    slots: Slot[];
    base: string;
    canBook: boolean;
    admin: boolean;
    students: Student[];
}) {
    const form = useForm({ service_id: offering.service_id, start: '', student_id: '' });
    return (
        <article className="panel service-card">
            <div className="service-card-heading">
                <span className="badge">{offering.duration_minutes} MINUTOS</span>
                <small>Limite de {offering.quantity} sessões/dia</small>
            </div>
            <h3>{offering.service_id}</h3>
            <p>{slots.length ? 'Escolha um horário de início.' : 'Sem horários disponíveis para este serviço.'}</p>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    form.transform((data) => (admin ? data : { service_id: data.service_id, start: data.start }));
                    form.post(`${base}/bookings`, { preserveScroll: true, onSuccess: () => form.reset('start') });
                }}
            >
                <Errors errors={form.errors} />
                {admin && canBook && (
                    <Field label="Reservar para">
                        <select
                            value={form.data.student_id}
                            onChange={(e) => form.setData('student_id', e.target.value)}
                            required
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
                <div className="time-slots">
                    {slots.map((slot) =>
                        canBook ? (
                            <label
                                key={slot.start}
                                className={`time-slot ${form.data.start === slot.start ? 'selected' : ''}`}
                                title={`Das ${slot.start} às ${slot.end}`}
                            >
                                <input
                                    type="radio"
                                    name={`start-${offering.id}`}
                                    checked={form.data.start === slot.start}
                                    onChange={() => form.setData('start', slot.start)}
                                    value={slot.start}
                                    required
                                />
                                {slot.start}
                            </label>
                        ) : (
                            <span key={slot.start} className="time-slot">
                                {slot.start}
                            </span>
                        ),
                    )}
                </div>
                {canBook && slots.length > 0 && (
                    <button className="button primary full" disabled={form.processing || !form.data.start}>
                        {form.processing
                            ? 'Reservando…'
                            : form.data.start
                              ? `Reservar às ${form.data.start}`
                              : 'Selecione um horário'}{' '}
                        ↗
                    </button>
                )}
            </form>
        </article>
    );
}
