import type { ReactNode } from 'react';

export function Field({
    label,
    error,
    hint,
    children,
}: {
    label: string;
    error?: string;
    hint?: string;
    children: ReactNode;
}) {
    return (
        <label className="field">
            <span>{label}</span>
            {children}
            {error && (
                <small className="field-error" role="alert">
                    {error}
                </small>
            )}
            {hint && <small className="field-hint">{hint}</small>}
        </label>
    );
}

export function Errors({ errors }: { errors: object }) {
    const messages = Object.values(errors).filter((message): message is string => typeof message === 'string');
    return messages.length > 0 ? (
        <div className="form-errors" role="alert">
            {[...new Set(messages)].map((message) => (
                <p key={message}>{message}</p>
            ))}
        </div>
    ) : null;
}

export function Empty({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="empty">
            <span className="empty-symbol" aria-hidden>
                ◌
            </span>
            <h3>{title}</h3>
            <p>{children}</p>
        </div>
    );
}
