#!/usr/bin/env bash
set -euo pipefail

project_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
target_os="${GOOS:-linux}"
target_arch="${GOARCH:-amd64}"
install_dependencies=true
run_tests=false

usage() {
    cat <<'HELP'
Uso: ./scripts/build-production.sh [opções]

Prepara um pacote de produção em dist/. O destino padrão é linux/amd64.

  --os linux|darwin    Sistema operacional do servidor (ou variável GOOS).
  --arch ARQUITETURA   Arquitetura do servidor (ou GOARCH; padrão: amd64).
  --skip-install      Usa node_modules existente, sem executar npm ci.
  --test              Executa também go test -race ./... no sistema local.
  -h, --help          Exibe esta ajuda.

Exemplos:
  ./scripts/build-production.sh
  ./scripts/build-production.sh --arch arm64
  ./scripts/build-production.sh --os darwin --arch arm64 --skip-install
  ./scripts/build-production.sh --test
HELP
}

fail() {
    printf 'Erro: %s\n' "$*" >&2
    exit 1
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --os)
            [[ $# -ge 2 ]] || fail 'Informe o valor de --os.'
            target_os="$2"
            shift 2
            ;;
        --arch)
            [[ $# -ge 2 ]] || fail 'Informe o valor de --arch.'
            target_arch="$2"
            shift 2
            ;;
        --skip-install) install_dependencies=false; shift ;;
        --test) run_tests=true; shift ;;
        -h|--help) usage; exit 0 ;;
        *) fail "Opção desconhecida: $1. Use --help." ;;
    esac
done

case "$target_os" in
    linux|darwin) ;;
    *) fail 'O destino deve ser linux ou darwin.' ;;
esac

for executable in go node npm tar mktemp awk; do
    command -v "$executable" >/dev/null 2>&1 || fail "Comando necessário não encontrado: $executable."
done
if command -v sha256sum >/dev/null 2>&1; then
    checksum_command=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
    checksum_command=(shasum -a 256)
else
    fail 'Instale sha256sum ou shasum para gerar o checksum do pacote.'
fi

cd "$project_dir"
if ! go tool dist list | awk -v target="$target_os/$target_arch" '$0 == target { found = 1 } END { exit !found }'; then
    fail "Destino Go inválido: $target_os/$target_arch."
fi
if [[ "$install_dependencies" == false && ! -d node_modules ]]; then
    fail 'node_modules não existe. Execute novamente sem --skip-install.'
fi

host_os="$(go env GOHOSTOS)"
host_arch="$(go env GOHOSTARCH)"
package_name="my-personal-$target_os-$target_arch"
work_dir="$(mktemp -d "${TMPDIR:-/tmp}/my-personal-build.XXXXXXXX")"
trap 'rm -rf -- "$work_dir"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
bundle_dir="$work_dir/$package_name"
mkdir -p "$bundle_dir"

if [[ "$install_dependencies" == true ]]; then
    printf '\nInstalando dependências do frontend...\n'
    npm ci --include=dev
fi

printf '\nVerificando tipos, lint e código Go...\n'
npm run types:check
npm run check
GOOS="$host_os" GOARCH="$host_arch" go vet ./...
if [[ "$run_tests" == true ]]; then
    GOOS="$host_os" GOARCH="$host_arch" go test -race ./...
fi

printf '\nGerando assets de produção...\n'
npm run build
[[ -s public/build/manifest.json ]] || fail 'O build não gerou public/build/manifest.json.'

printf '\nCompilando o backend para %s/%s...\n' "$target_os" "$target_arch"
CGO_ENABLED=0 GOOS="$target_os" GOARCH="$target_arch" \
    go build -trimpath -ldflags='-s -w' -o "$bundle_dir/app" .

printf '\nMontando o pacote de distribuição...\n'
COPYFILE_DISABLE=1 tar --exclude=public/hot --exclude=public/storage --exclude=.DS_Store -cf - public |
    tar -xf - -C "$bundle_dir"
mkdir -p "$bundle_dir/storage/app/private" "$bundle_dir/storage/app/public" \
    "$bundle_dir/storage/framework/sessions" "$bundle_dir/storage/logs"
cp README.md "$bundle_dir/README.md"

cat > "$bundle_dir/.env.example" <<'ENV'
APP_NAME="My Personal"
APP_ENV=production
APP_DEBUG=false
APP_URL=https://seu-dominio.com
APP_TIMEZONE=America/Sao_Paulo
APP_KEY=

SERVER_HOST=127.0.0.1
SERVER_PORT=8000
DATABASE_URL=postgres://USUARIO:SENHA@HOST:5432/personal

SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database
INERTIA_SSR=false
LOG_CHANNEL=stderr
LOG_LEVEL=info
ENV

cat > "$bundle_dir/DEPLOY.md" <<'DEPLOY'
# Instalação em produção

Este pacote contém o executável, os assets e um modelo de configuração.
O servidor não precisa de Go ou Node; precisa de acesso ao PostgreSQL.

Na primeira instalação, execute os comandos a partir da pasta extraída:

```sh
cp .env.example .env
# Edite .env: conexão PostgreSQL, domínio e demais valores do servidor.
./app key:generate
./app migrate --force
./app app:admin
./app
```

Gere a APP_KEY apenas na primeira instalação e preserve-a nos próximos deploys.
Mantenha a pasta storage/ com permissão de escrita para o usuário da aplicação.
As fotos dos profissionais ficam em storage/app/public; preserve essa pasta
entre deploys. Em instâncias com disco efêmero ou múltiplos servidores,
configure um bucket público para o disco public antes de gerar o build.
Configure HTTPS no proxy reverso e mantenha ./app sob um gerenciador de serviços.
Em containers, configure SERVER_HOST=0.0.0.0 se precisar receber conexões externas.
Se usar um proxy, configure os endereços confiáveis em bootstrap/app.go antes do build.
O endpoint de saúde é /up.

Nas atualizações, preserve .env e storage/, substitua o executável e os assets,
execute ./app migrate --force e reinicie o serviço. Não recrie a chave ou o
administrador a cada atualização.

Se a aplicação passar a despachar jobs, execute ./app queue:work em um processo
separado e reinicie também os workers em cada deploy.
DEPLOY

chmod 755 "$bundle_dir/app"
mkdir -p "$project_dir/dist"
COPYFILE_DISABLE=1 tar -czf "$work_dir/$package_name.tar.gz" -C "$work_dir" "$package_name"
mv -f "$work_dir/$package_name.tar.gz" "$project_dir/dist/$package_name.tar.gz"
(
    cd "$project_dir/dist"
    "${checksum_command[@]}" "$package_name.tar.gz" > "$package_name.tar.gz.sha256"
)

printf '\nBuild preparado:\n  %s/dist/%s.tar.gz\n  %s/dist/%s.tar.gz.sha256\n' \
    "$project_dir" "$package_name" "$project_dir" "$package_name"
printf '\nAs instruções para o servidor estão em DEPLOY.md dentro do pacote.\n'
if [[ "$run_tests" == false ]]; then
    printf 'Os testes Go completos são opcionais: execute o script com --test para incluí-los.\n'
fi
