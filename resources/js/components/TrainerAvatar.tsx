export default function TrainerAvatar({
    name,
    photoURL,
    className = '',
}: {
    name: string;
    photoURL: string | null;
    className?: string;
}) {
    const initials = name
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map((part) => part[0])
        .join('');
    return (
        <span className={`large-avatar ${className}`}>
            {photoURL ? <img src={photoURL} alt={`Foto de ${name}`} loading="lazy" decoding="async" /> : initials}
        </span>
    );
}
