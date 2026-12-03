import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { Empty, Errors } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';
import { clock, formatDate } from '@/types/personal';

interface Booking {
    id: string;
    trainer_name: string;
    work_date: string;
    service_id: string;
    start_minute: number;
    end_minute: number;
}

export default function Index({ bookings }: { bookings: Booking[] }) {
    return (
        <AppLayout
            title="Minhas reservas"
            description="Um tempo reservado para cuidar de você."
            action={
                <Link href="/schedule" className="button primary">
                    Reservar sessão ↗
                </Link>
            }
        >
            {bookings.length === 0 ? (
                <div className="panel">
                    <Empty title="Seu próximo encontro está por vir.">
                        Explore a agenda, escolha um treinador e reserve sua primeira sessão.
                    </Empty>
                </div>
            ) : (
                <div className="reservation-list">
                    {bookings.map((booking) => (
                        <Reservation key={booking.id} booking={booking} />
                    ))}
                </div>
            )}
        </AppLayout>
    );
}

function Reservation({ booking }: { booking: Booking }) {
    const form = useForm({});
    const [confirm, setConfirm] = useState(false);
    return (
        <article className="panel reservation">
            <div className="reservation-date">
                <strong>{booking.work_date.slice(8)}</strong>
                <span>
                    {booking.work_date.slice(5, 7)} / {booking.work_date.slice(0, 4)}
                </span>
            </div>
            <div className="reservation-info">
                <span className="badge">{formatDate(booking.work_date)}</span>
                <h2>{booking.service_id}</h2>
                <p>
                    {booking.trainer_name} · {clock(booking.start_minute)} às {clock(booking.end_minute)}
                </p>
                <Errors errors={form.errors} />
            </div>
            <div className="reservation-action">
                {confirm ? (
                    <>
                        <p>Cancelar esta sessão?</p>
                        <div className="button-row">
                            <button className="button secondary small" onClick={() => setConfirm(false)}>
                                Manter
                            </button>
                            <button
                                className="button danger small"
                                disabled={form.processing}
                                onClick={() =>
                                    form.delete(`/me/bookings/${booking.id}`, {
                                        preserveScroll: true,
                                        onFinish: () => setConfirm(false),
                                    })
                                }
                            >
                                {form.processing ? 'Cancelando…' : 'Sim, cancelar'}
                            </button>
                        </div>
                    </>
                ) : (
                    <button className="muted-link" onClick={() => setConfirm(true)}>
                        Cancelar reserva
                    </button>
                )}
            </div>
        </article>
    );
}
