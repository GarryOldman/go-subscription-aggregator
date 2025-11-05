# Subscription Aggregator (Go)


## Запуск
1. Скопируйте `.env.example` в `.env` и при необходимости подправьте `DATABASE_URL`.
2. `docker compose up --build`
3. Откройте Swagger: `http://localhost:8080/swagger/index.html` (эндпоинт монтируется в роутере на `/swagger` через `httpSwagger.WrapHandler`).


## Примеры
### Создать подписку
POST /subscriptions
```json
{
"service_name": "Yandex Plus",
"price": 400,
"user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
"start_date": "07-2025"
}