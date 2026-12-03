import { Form, Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { roles, type SharedProps } from '@/types/personal';

export default function AppLayout({
    title,
    description,
    action,
    children,
}: {
    title: string;
    description?: string;
    action?: ReactNode;
    children: ReactNode;
}) {
    const page = usePage<SharedProps>();
    const user = page.props.auth.user;
    const success = page.flash.success;
    const links = [
        { href: '/dashboard', label: 'Visão geral', symbol: '◈' },
        { href: '/schedule', label: 'Agenda', symbol: '▦' },
        { href: '/trainers', label: 'Treinadores', symbol: '↗' },
        ...(user?.role === 'administrador'
            ? [
                  { href: '/students', label: 'Alunos', symbol: '◎' },
                  { href: '/accounts', label: 'Contas de acesso', symbol: '⊞' },
              ]
            : []),
        ...(user?.role === 'estudante' && user.student_id
            ? [{ href: '/me/bookings', label: 'Minhas reservas', symbol: '✓' }]
            : []),
    ];

    return (
        <div className="app-shell">
            <Head title={`${title} · My Personal`} />
            <aside className="sidebar">
                <Link href="/dashboard" className="brand">
                    <span className="brand-mark">
                        m<span>p</span>
                    </span>
                    <span>
                        my personal<small>ESPAÇO PARA EVOLUIR</small>
                    </span>
                </Link>
                <div className="sidebar-label">SEU ESPAÇO</div>
                <nav aria-label="Navegação principal">
                    {links.map((link) => (
                        <Link
                            key={link.href}
                            href={link.href}
                            className={`nav-link ${page.url.split('?')[0] === link.href || (link.href !== '/dashboard' && page.url.startsWith(`${link.href}/`)) ? 'active' : ''}`}
                        >
                            <span aria-hidden>{link.symbol}</span>
                            {link.label}
                        </Link>
                    ))}
                </nav>
                <div className="sidebar-bottom">
                    <span className="avatar">{user?.name.slice(0, 1)}</span>
                    <div>
                        <strong>{user?.name}</strong>
                        <small>{user ? roles[user.role] : ''}</small>
                    </div>
                    <Form action="/logout" method="post">
                        <button className="logout" title="Sair" aria-label="Sair da conta">
                            ↪
                        </button>
                    </Form>
                </div>
            </aside>
            <div className="main-shell">
                <header className="topbar">
                    <span>Movimento com propósito.</span>
                    <span className="topbar-status">
                        <i /> My Personal
                    </span>
                </header>
                <main id="main-content">
                    <div className="page-heading">
                        <div>
                            <p className="eyebrow">MY PERSONAL / SEU DIA EM MOVIMENTO</p>
                            <h1>{title}</h1>
                            {description && <p className="page-description">{description}</p>}
                        </div>
                        {action}
                    </div>
                    {typeof success === 'string' && (
                        <div role="status" className="notice">
                            ✓ {success}
                        </div>
                    )}
                    {children}
                </main>
                <footer className="app-footer">
                    Cada sessão, um passo à frente.<span>MY PERSONAL</span>
                </footer>
            </div>
        </div>
    );
}
