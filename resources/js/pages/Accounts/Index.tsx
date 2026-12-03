import { Link, useForm } from '@inertiajs/react';
import { Empty, Errors } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';
import { roles, type Trainer, type User } from '@/types/personal';

interface SupportLink {
    user_id: number;
    trainer_id: string;
}

export default function Index({
    accounts,
    trainers,
    links,
}: {
    accounts: User[];
    trainers: Trainer[];
    links: SupportLink[];
}) {
    return (
        <AppLayout
            title="Contas de acesso"
            description="Perfis e permissões para trabalhar em conjunto."
            action={
                <Link href="/accounts/create" className="button primary">
                    Nova conta ＋
                </Link>
            }
        >
            <div className="panel">
                <div className="panel-heading">
                    <h2>Pessoas com acesso</h2>
                    <span className="badge">{accounts.length} CONTAS</span>
                </div>
                {accounts.length === 0 ? (
                    <Empty title="Nenhuma conta cadastrada.">Crie uma conta para dar acesso ao aplicativo.</Empty>
                ) : (
                    <div className="table-scroll">
                        <table>
                            <thead>
                                <tr>
                                    <th>Pessoa</th>
                                    <th>Usuário</th>
                                    <th>Perfil</th>
                                    <th>Vínculos</th>
                                </tr>
                            </thead>
                            <tbody>
                                {accounts.map((account) => (
                                    <tr key={account.id}>
                                        <td>
                                            <strong>{account.name}</strong>
                                            <small>{account.email}</small>
                                        </td>
                                        <td>{account.username ?? 'Sem usuário de acesso'}</td>
                                        <td>
                                            <span className="badge">{roles[account.role]}</span>
                                        </td>
                                        <td>
                                            {account.role === 'apoio' ? (
                                                <SupportLinks
                                                    key={`${account.id}-${links
                                                        .filter((l) => l.user_id === account.id)
                                                        .map((l) => l.trainer_id)
                                                        .join()}`}
                                                    account={account}
                                                    trainers={trainers}
                                                    selected={links
                                                        .filter((l) => l.user_id === account.id)
                                                        .map((l) => l.trainer_id)}
                                                />
                                            ) : account.trainer_id ? (
                                                trainers.find((t) => t.id === account.trainer_id)?.name
                                            ) : account.student_id ? (
                                                'Cadastro de aluno vinculado'
                                            ) : (
                                                'Acesso administrativo'
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>
        </AppLayout>
    );
}

function SupportLinks({ account, trainers, selected }: { account: User; trainers: Trainer[]; selected: string[] }) {
    const form = useForm({ trainer_ids: selected });
    return (
        <details className="support-links">
            <summary>{selected.length} treinador(es) · editar</summary>
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(`/accounts/${account.id}/trainers`, { preserveScroll: true });
                }}
            >
                <Errors errors={form.errors} />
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
                <button disabled={form.processing} className="button secondary small">
                    Salvar vínculos
                </button>
            </form>
        </details>
    );
}
