import { Link, usePage } from '@inertiajs/react';
import { Empty } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps, Trainer } from '@/types/personal';

export default function Index({ trainers }: { trainers: Trainer[] }) {
    const admin = usePage<SharedProps>().props.auth.user?.role === 'administrador';
    return (
        <AppLayout
            title="Treinadores"
            description="Pessoas que acompanham cada passo da evolução."
            action={
                admin && (
                    <Link className="button primary" href="/trainers/create">
                        Novo treinador <span>＋</span>
                    </Link>
                )
            }
        >
            <div className="section-heading">
                <h2>Profissionais</h2>
                <span>{trainers.length} CADASTRADOS</span>
            </div>
            {trainers.length === 0 ? (
                <div className="panel">
                    <Empty title="Os próximos encontros começam aqui.">
                        {admin
                            ? 'Cadastre o primeiro treinador para começar a organizar os atendimentos.'
                            : 'Nenhum treinador disponível para sua conta no momento.'}
                    </Empty>
                </div>
            ) : (
                <div className="trainer-grid">
                    {trainers.map((trainer) => (
                        <article className="trainer-card" key={trainer.id}>
                            <div className="trainer-card-top">
                                <span className="large-avatar">
                                    {trainer.name
                                        .split(' ')
                                        .slice(0, 2)
                                        .map((name) => name[0])
                                        .join('')}
                                </span>
                                <span className="badge">TREINADOR</span>
                            </div>
                            <h2>{trainer.name}</h2>
                            <p>{trainer.email}</p>
                            <p>{trainer.phone || 'Telefone não informado'}</p>
                            <div className="trainer-card-footer">
                                <Link
                                    href={`/schedule?trainer=${encodeURIComponent(trainer.id)}`}
                                    className="text-link"
                                >
                                    Ver agenda ↗
                                </Link>
                                {admin && (
                                    <Link
                                        className="muted-link"
                                        href={`/trainers/${encodeURIComponent(trainer.id)}/edit`}
                                    >
                                        Editar
                                    </Link>
                                )}
                            </div>
                        </article>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
