# REPCLUB API (Gin + Go)

Backend API para plataforma de estúdio/academia com:
- autenticação JWT (`user` e `admin`)
- planos e assinaturas
- reservas de aulas com prevenção de duplicidade
- checkout Stripe + webhook assinado
- endpoints administrativos e analytics
- DynamoDB como banco principal

## Stack

- Go + Gin
- AWS DynamoDB (produção) / LocalStack (desenvolvimento local)
- Stripe Checkout + Webhooks
- AWS SES (envio de e-mails)

## Quick Start (Docker)

1. Copie o arquivo de ambiente:
```bash
cp .env.example .env
```
2. Suba os serviços:
```bash
docker compose up --build
```
3. Endpoints locais:
- API: `http://localhost:8080`
- LocalStack (DynamoDB): `http://localhost:4566`

## Run Local (sem Docker)

1. Configure o `.env` (ou variáveis de ambiente).
2. Instale dependências:
```bash
go mod tidy
```
3. Execute a API:
```bash
go run ./cmd/server
```

## Health Check

`GET /health`

Resposta:

```json
{
  "status": "ok",
  "database": "dynamodb"
}
```

## Variáveis de Ambiente Principais

- `APP_ENV`, `APP_PORT`, `JWT_SECRET`
- `ENABLE_MOCK_SESSION` (padrão: `false`)
- `AWS_REGION`, `DYNAMO_ENDPOINT_URL`
- `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`
- `DYNAMO_USERS_TABLE`, `DYNAMO_PLANS_TABLE`, `DYNAMO_MEMBERSHIPS_TABLE`
- `DYNAMO_SLOTS_TABLE`, `DYNAMO_BOOKINGS_TABLE`, `DYNAMO_PAYMENTS_TABLE`
- `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_CURRENCY`
- `STRIPE_SUCCESS_URL`, `STRIPE_CANCEL_URL`
- `EMAIL_FROM`, `FRONTEND_URL`
- `ADMIN_EMAIL`, `ADMIN_PASSWORD`

## Endpoints Principais

- `GET /health`
- `POST /auth/register`
- `POST /auth/login`
- `POST /auth/forgot-password`
- `POST /auth/mock-session`
- `POST /contact`
- `PATCH /users/:id`
- `GET /memberships/user/:userId`
- `PATCH /memberships/:membershipId/cancel`
- `GET /slots`
- `POST /bookings`
- `GET /bookings/user/:userId`
- `PATCH /bookings/:bookingId/cancel`
- `POST /payments/checkout-session`
- `GET /payments/user/:userId`
- `POST /webhooks/stripe`
- `GET /admin/analytics`

### Endpoints Admin adicionais

- `GET /admin/users`
- `GET /admin/users/:id`
- `DELETE /admin/users/:id`
- `POST /admin/users/disable`
- `POST /admin/users/reset-password`
- `GET /admin/bookings`
- `POST /admin/bookings/cancel`
- `POST /admin/slots/create`
- `DELETE /admin/slots/:slotId`
- `GET /admin/memberships`
- `POST /admin/memberships/create`
- `GET /admin/memberships/plans`
- `POST /admin/memberships/plans/create`
- `DELETE /admin/memberships/plans/:planId`
- `GET /admin/payments`

## Stripe Checkout

Fluxo implementado:
1. `POST /payments/checkout-session` cria sessão no Stripe.
2. Stripe redireciona usuário para `successUrl`/`cancelUrl`.
3. `POST /webhooks/stripe` processa eventos assinados e atualiza pagamento/membership.

Eventos esperados no webhook:
- `checkout.session.completed`
- `checkout.session.expired`
- `payment_intent.payment_failed`

Exemplo de request para checkout:

```json
{
  "planId": "plan_premium",
  "successUrl": "http://localhost:3000/checkout/success",
  "cancelUrl": "http://localhost:3000/checkout/cancel"
}
```

## Sessão Mock (somente desenvolvimento)

- Endpoint: `POST /auth/mock-session`
- Controlado por: `ENABLE_MOCK_SESSION=true|false`
- Em produção, manter desativado.

Exemplo:

```json
{
  "user_id": "9f813f58-4ce2-4f6f-a4f8-2708b6140d9e",
  "name": "Booking Tester",
  "email": "booking.tester@repclub.local",
  "role": "user"
}
```

## Segurança e Regras de Negócio

- `POST /webhooks/stripe` é público por necessidade, protegido por assinatura Stripe.
- `POST /auth/forgot-password` retorna mensagem genérica (não vaza existência de e-mail).
- Apenas usuário com membership ativa e não expirada pode reservar aula.
- O mesmo usuário não pode ter duas reservas ativas para o mesmo slot.

## Documentação Técnica

- Modelo de dados DynamoDB: [`internal/database/dynamodb_design.md`](internal/database/dynamodb_design.md)
