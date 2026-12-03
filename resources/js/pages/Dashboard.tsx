import { Link, usePage } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { formatDate, type SharedProps } from '@/types/personal';

export default function Dashboard({ today }: { today: string }) {
    const user = usePage<SharedProps>().props.auth.user;
    const admin = user?.role === 'administrador';
    return (
        <AppLayout
            title={`Olá, ${user?.name.split(' ')[0] ?? ''}.`}
            description={formatDate(today)}
            action={<span className="badge">VAMOS MOVIMENTAR O DIA</span>}
        >
            <section className="welcome-panel">
                <div>
                    <p className="eyebrow">CADA ENCONTRO FAZ A DIFERENÇA</p>
                    <h2>
                        Uma boa rotina
                        <br />
                        abre <em>novos caminhos.</em>
                    </h2>
                    <p>
                        {user?.role === 'estudante'
                            ? 'Encontre seu treinador, escolha um horário e reserve um tempo para você.'
                            : 'Organize os atendimentos e abra espaço para o que realmente importa: as pessoas.'}
                    </p>
                    <Link href="/schedule" className="button primary">
                        Explorar agenda <span aria-hidden>↗</span>
                    </Link>
                </div>
                <div className="welcome-graphic" aria-hidden>
                    <div />
                    <div />
                    <div />
                    <span>
                        SEU RITMO.
                        <br />
                        SUA EVOLUÇÃO.
                    </span>
                </div>
            </section>
            <div className="section-heading">
                <h2>Seu próximo movimento</h2>
                <span>ACESSOS RÁPIDOS</span>
            </div>
            <div className="quick-grid">
                <Link href="/schedule" className="quick-card">
                    <span className="card-number">01 / ORGANIZAR</span>
                    <span className="quick-icon">▦</span>
                    <h3>Agenda e horários</h3>
                    <p>
                        {user?.role === 'estudante'
                            ? 'Veja os horários disponíveis e reserve sua sessão.'
                            : 'Configure jornadas, serviços e vagas de cada dia.'}
                    </p>
                    <span className="card-arrow">↗</span>
                </Link>
                <Link href="/trainers" className="quick-card">
                    <span className="card-number">02 / CONECTAR</span>
                    <span className="quick-icon">↗</span>
                    <h3>Treinadores</h3>
                    <p>
                        {admin
                            ? 'Cadastre profissionais e acompanhe suas agendas.'
                            : 'Encontre os profissionais e acesse suas agendas.'}
                    </p>
                    <span className="card-arrow">↗</span>
                </Link>
                <Link
                    href={
                        admin
                            ? '/students'
                            : user?.role === 'estudante' && user.student_id
                              ? '/me/bookings'
                              : '/schedule'
                    }
                    className="quick-card"
                >
                    <span className="card-number">03 / ACOMPANHAR</span>
                    <span className="quick-icon">◎</span>
                    <h3>{admin ? 'Alunos' : user?.role === 'estudante' ? 'Minhas reservas' : 'Seu dia'}</h3>
                    <p>
                        {admin
                            ? 'Mantenha os cadastros e as informações dos alunos em dia.'
                            : user?.role === 'estudante'
                              ? 'Consulte suas sessões e organize seus próximos encontros.'
                              : 'Consulte os atendimentos e planeje os próximos encontros.'}
                    </p>
                    <span className="card-arrow">↗</span>
                </Link>
            </div>
        </AppLayout>
    );
}
