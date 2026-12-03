import { Link } from '@inertiajs/react';
import { Empty } from '@/components/Fields';
import AppLayout from '@/layouts/AppLayout';
import type { Student } from '@/types/personal';

export default function Index({ students }: { students: Student[] }) {
    return (
        <AppLayout
            title="Alunos"
            description="Cada pessoa tem uma história. Acompanhe o começo de cada uma."
            action={
                <Link href="/students/create" className="button primary">
                    Novo aluno ＋
                </Link>
            }
        >
            <div className="panel">
                <div className="panel-heading">
                    <h2>Todos os alunos</h2>
                    <span className="badge">{students.length} CADASTRADOS</span>
                </div>
                {students.length === 0 ? (
                    <Empty title="Espaço para novas histórias.">
                        Cadastre o primeiro aluno para começar a reservar sessões.
                    </Empty>
                ) : (
                    <div className="table-scroll">
                        <table>
                            <thead>
                                <tr>
                                    <th>Aluno</th>
                                    <th>Contato</th>
                                    <th>Nascimento</th>
                                    <th>Peso / altura</th>
                                    <th>Observações</th>
                                </tr>
                            </thead>
                            <tbody>
                                {students.map((student) => (
                                    <tr key={student.id}>
                                        <td>
                                            <strong>{student.name}</strong>
                                            <small>{student.sex}</small>
                                        </td>
                                        <td>
                                            {student.email}
                                            <small>{student.phone}</small>
                                        </td>
                                        <td>{student.birth_date.split('-').reverse().join('/')}</td>
                                        <td>
                                            {student.weight_grams / 1000} kg
                                            <small>{student.height_millimeters / 10} cm</small>
                                        </td>
                                        <td className="notes-cell">{student.notes}</td>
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
