CREATE INDEX IF NOT EXISTS ix_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX IF NOT EXISTS ix_subscriptions_service_name ON subscriptions(service_name);
CREATE INDEX IF NOT EXISTS ix_subscriptions_start_month ON subscriptions(start_month);