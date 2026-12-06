# My Personal

Aplicação Laravel for Go para gerenciar treinadores, alunos, agendas e reservas de sessões. Frontend em Inertia 3, React, TypeScript e Tailwind 4.

## Executar

Requisitos: Go 1.27, PostgreSQL e Node compatível com `package.json`.

O `.env` configura a conexão (`DATABASE_URL`), a chave da aplicação (`APP_KEY`) e o fuso dos atendimentos (`APP_TIMEZONE`, inicialmente `America/Sao_Paulo`). Sessões, cache e filas usam PostgreSQL. O Redis não é necessário na configuração padrão.

```sh
npm ci
go run . migrate
go run . app:admin
npm run dev
```

Acesse `http://localhost:8000/login`. O comando `app:admin` solicita nome de usuário, e-mail, nome completo e uma senha com pelo menos 15 caracteres. A senha é digitada em um prompt oculto e armazenada com bcrypt. O limite do bcrypt é 72 bytes. Não há credenciais padrão nem cadastro público de contas.

Se preferir, informe os dados não secretos como opções:

```sh
go run . app:admin --username=admin --email=admin@example.com --name="Administrador"
```

As migrations originais permanecem intactas. Uma nova migration adiciona as tabelas do My Personal e os campos de perfil em `users`, preservando registros existentes. Não use `migrate:fresh` para atualizar um banco com dados.

## Fluxo de uso

1. Entre com a conta de administrador.
2. Cadastre treinadores e alunos.
3. Crie as contas de acesso e vincule cada treinador ou aluno ao seu cadastro.
4. Para contas de apoio, selecione os treinadores atendidos.
5. Abra **Agenda**, escolha o treinador e a data e configure a jornada e os serviços.
6. O aluno consulta horários, reserva sessões e acompanha ou cancela suas próprias reservas. O administrador também pode reservar em nome de um aluno.

## Perfis

| Perfil | Acesso |
| --- | --- |
| Administrador | Cadastros, contas, vínculos e todas as agendas; reservas em nome de alunos. |
| Apoio | Agendas dos treinadores vinculados. |
| Treinador | Própria agenda. |
| Estudante | Treinadores, disponibilidade e próprias reservas. |

Cadastros de alunos e treinadores são independentes das contas de acesso. O aluno registra nome, e-mail, telefone, sexo, nascimento, peso, altura e observações. A interface recebe peso em kg e altura em cm; a persistência usa gramas e milímetros inteiros.

## Foto do profissional

O administrador pode adicionar uma foto opcional ao cadastrar ou editar um treinador, substituir a imagem ou remover a foto atual. São aceitos JPG, PNG e WebP de até 2 MB, com validação do conteúdo pelo framework.

As fotos usam a API `storage` do Laravel e o disco nomeado `public`. Localmente, ficam em `storage/app/public/trainers/photos/`, com nomes aleatórios gerados por `Upload.Store`. O banco guarda somente `photo_path`; as URLs são geradas por `storage.Use("public").URL`. O Laravel serve os arquivos em `/storage`, sem precisar criar um link simbólico.

Ao editar sem enviar uma imagem, a foto é mantida. A substituição ou remoção apaga a imagem anterior depois da confirmação da transação. Se o cadastro falhar depois do upload, o novo arquivo é removido.

Em produção, preserve `storage/app/public` entre deploys e use um volume persistente para armazenamento local. Em ambientes com múltiplas instâncias ou discos efêmeros, configure armazenamento de objetos para o disco `public`. No Laravel Cloud, associe um bucket público com o nome `public`; o framework substitui o disco local e as fotos continuam usando a mesma API. Para serviços compatíveis com S3, configure o disco `public` com `config.S3Disk` em `bootstrap/app.go`, incluindo o bucket e sua URL pública.

## Regras da agenda

- A jornada e os serviços são configurados por treinador e data, sem recorrência semanal.
- Cada serviço define sua duração e uma cota de sessões no dia.
- Os inícios avançam a cada 15 minutos a partir do começo da jornada. Exemplo: início às 09:05 gera opções às 09:05, 09:20 e assim por diante.
- A sessão deve caber inteira na jornada. `24:00` é permitido como término.
- Reservas não se sobrepõem, mesmo entre serviços diferentes do mesmo treinador. Sessões consecutivas podem encostar.
- Reservar, alterar a agenda e cancelar usam transações e a mesma trava do dia no PostgreSQL.
- Alterações não podem invalidar horários, durações, serviços ou vagas já reservados.
- O aluno reserva usando a identidade da sessão, sem poder escolher outro aluno.
- O cancelamento é permitido somente antes do início da sessão, no fuso configurado. Ele remove a reserva e devolve o horário e a cota do serviço.

## Estrutura

- `bootstrap/app.go`: configuração do Laravel, sessão e props compartilhadas.
- `routes/web.go`: páginas e ações protegidas.
- `handlers/`: recursos HTTP, validação, autorização e respostas Inertia/JSON.
- `models/`: persistência, políticas de acesso e cálculo de horários.
- `actions/`: operações transacionais de contas, agendas e reservas.
- `services/services.go`: configurações da aplicação, incluindo o fuso.
- `database/migrations/`: migrations incrementais.
- `resources/js/`: páginas, layout, componentes e tipos do frontend.
- `tests/feature/`: testes HTTP com PostgreSQL isolado pelo Laravel.

A autenticação utiliza a sessão do Laravel, CSRF e cookies, substituindo os tokens Bearer em memória do aplicativo antigo. As rotas dos recursos podem responder JSON com `Accept: application/json`, usando a sessão autenticada. Não existe compatibilidade com os tokens antigos.

As funcionalidades foram adaptadas do projeto `mypersonal`; os dados do banco antigo não são importados automaticamente. Senhas antigas usam PBKDF2 e não podem ser copiadas diretamente para o campo bcrypt do Laravel.

## Verificações

```sh
go test -race ./...
go vet ./...
npm run types:check
npm run check
npm run build
```

Os testes de feature usam a conexão do `.env` e criam um banco de teste separado, com sufixo `_test_N`. O usuário PostgreSQL precisa de permissão para criar bancos. Os dados dos testes são revertidos ao final de cada teste.

## Produção

Para verificar o projeto, compilar e gerar um pacote para Linux AMD64:

```sh
./scripts/build-production.sh
```

O script instala as dependências com `npm ci --include=dev`, verifica TypeScript, lint e `go vet`, gera os assets e compila o Go com CGO desativado. Para incluir os testes completos com PostgreSQL, adicione `--test`.

```sh
# Servidor Linux ARM64
./scripts/build-production.sh --arch arm64

# Reutilizar as dependências locais já instaladas
./scripts/build-production.sh --skip-install

# Ver todas as opções
./scripts/build-production.sh --help
```

O resultado fica em `dist/my-personal-linux-amd64.tar.gz`, acompanhado de um checksum SHA-256. O pacote contém `app`, `public/`, pastas vazias de `storage/`, um `.env.example` de produção e instruções em `DEPLOY.md`. Credenciais locais, uploads, logs, sessões e `public/hot` não são incluídos. O script prepara o pacote; as migrations e a criação do administrador são executadas no servidor.

Para fazer o build manualmente:

```sh
npm run build
go build -o app .
./app migrate --force
./app serve
```

Configure `APP_ENV=production`, `APP_DEBUG=false`, `APP_URL`, `APP_KEY`, `DATABASE_URL` e `APP_TIMEZONE` no ambiente de implantação. O binário precisa dos assets em `public/build/`. SSR está desativado por padrão.
