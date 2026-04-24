# Projeto Auth PoC (Keycloak ↔ Hydra)

Este projeto é uma prova de conceito de autenticação OAuth2/OpenID Connect em Go.

Ele foi originalmente estruturado para funcionar com Keycloak, mas foi adaptado para rodar com ORY Hydra, conforme solicitado em avaliação técnica.

## Visão Geral

- App Go → OAuth2 Client
- Provider OAuth2:
  - Keycloak (original)
  - Hydra (atual)
- Fluxo: Authorization Code Flow

## Importante

Código foi pensado para Keycloak, mas execução atual usa Hydra via ENV.

## Arquitetura

Browser → Go App (3001) → Hydra (4444) → Consent App (3000)

## Estrutura

.
├── main.go
├── go.mod
├── docker-compose.hydra.yml
├── hydra/
│   └── hydra.yml
└── scripts/
    └── run-hydra.sh

## Como rodar

### Subir Hydra
./scripts/run-hydra.sh

### Rodar app
export APP_PORT=3001
export OAUTH_CLIENT_ID=go-client
export OAUTH_CLIENT_SECRET=change-me
export OAUTH_REDIRECT_URL=http://localhost:3000/callback
export OAUTH_AUTH_URL=http://localhost:4444/oauth2/auth
export OAUTH_TOKEN_URL=http://localhost:4444/oauth2/token

go run .

## Teste

http://localhost:3001

## Endpoints

- App: http://localhost:3001
- Hydra: http://localhost:4444
- Admin: http://localhost:4445
- Consent: http://localhost:3000

## Resumo

App Go é OAuth client.
Hydra é Authorization Server.
Login/consent é externo.

## Rodar o Hydra
```bash
. scripts/run-hydra.sh
```
