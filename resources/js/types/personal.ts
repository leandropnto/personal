export interface User {
    id: number;
    name: string;
    email: string;
    username: string | null;
    role: 'administrador' | 'apoio' | 'treinador' | 'estudante';
    trainer_id: string | null;
    student_id: string | null;
}

export interface SharedProps {
    [key: string]: unknown;
    auth: { user: User | null };
}

export interface Trainer {
    id: string;
    name: string;
    email: string;
    phone: string | null;
    photo_url: string | null;
}

export interface Student extends Omit<Trainer, 'phone' | 'photo_url'> {
    phone: string;
    sex: string;
    birth_date: string;
    weight_grams: number;
    height_millimeters: number;
    notes: string;
}

export interface Offering {
    id: number;
    service_id: string;
    duration_minutes: number;
    quantity: number;
}

export interface Booking {
    id: string;
    offering_id: number;
    student_id: string;
    start_minute: number;
    end_minute: number;
}

export const roles = {
    administrador: 'Administrador',
    apoio: 'Apoio',
    treinador: 'Treinador',
    estudante: 'Aluno',
};

export function clock(minute: number): string {
    return `${Math.floor(minute / 60)
        .toString()
        .padStart(2, '0')}:${(minute % 60).toString().padStart(2, '0')}`;
}

export function formatDate(date: string): string {
    return new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'long', year: 'numeric' }).format(
        new Date(`${date}T12:00:00`),
    );
}
