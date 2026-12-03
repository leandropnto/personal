import { Form, Head } from '@inertiajs/react';
import { Field } from '@/components/Fields';

export default function Login() {
    return (
        <div className="login-page">
            <Head title="Entrar · My Personal" />
            <section className="login-story">
                <div className="brand light">
                    <span className="brand-mark">
                        m<span>p</span>
                    </span>
                    <span>
                        my personal<small>ESPAÇO PARA EVOLUIR</small>
                    </span>
                </div>
                <div className="login-message">
                    <p className="eyebrow">ROTINA, ENCONTRO, EVOLUÇÃO.</p>
                    <h1>
                        O próximo passo
                        <br />
                        começa <em>aqui.</em>
                    </h1>
                    <p>
                        Mais tempo para cuidar de pessoas.
                        <br />
                        Mais espaço para colocar o seu dia em movimento.
                    </p>
                </div>
                <div className="login-art" aria-hidden>
                    <div />
                    <div />
                    <div />
                    <span>UM MOVIMENTO DE CADA VEZ</span>
                </div>
                <small className="login-footer">Sua agenda. Suas conexões. Seu ritmo.</small>
            </section>
            <section className="login-form">
                <div className="login-form-inner">
                    <span className="badge">BEM-VINDO DE VOLTA</span>
                    <h2>Bom ter você aqui.</h2>
                    <p>Entre na sua conta para continuar.</p>
                    <Form action="/login" method="post" resetOnSuccess={['password']}>
                        {({ errors, processing }) => (
                            <>
                                <Field label="Usuário" error={errors.username}>
                                    <input
                                        name="username"
                                        autoComplete="username"
                                        autoFocus
                                        required
                                        placeholder="Seu nome de usuário"
                                    />
                                </Field>
                                <Field label="Senha" error={errors.password}>
                                    <input
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        required
                                        placeholder="Sua senha"
                                    />
                                </Field>
                                <label className="checkbox-line">
                                    <input type="checkbox" name="remember" value="1" /> Manter conectado
                                </label>
                                <button className="button primary full" disabled={processing}>
                                    {processing ? 'Entrando…' : 'Entrar na minha conta'}
                                    <span aria-hidden>↗</span>
                                </button>
                            </>
                        )}
                    </Form>
                    <p className="login-help">Precisa de acesso? Fale com o administrador.</p>
                </div>
                <small className="login-copyright">MY PERSONAL · CONEXÕES QUE MOVIMENTAM</small>
            </section>
        </div>
    );
}
