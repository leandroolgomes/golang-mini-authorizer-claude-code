-- Criar conta de teste no PostgreSQL
INSERT INTO accounts (id, client_id, balance, status, created_at, updated_at) 
VALUES (
    '123e4567-e89b-12d3-a456-426614174000'::uuid,
    '789e0123-e45b-67c8-d901-234567890123'::uuid,
    1000.00,
    'ATIVA',
    NOW(),
    NOW()
) ON CONFLICT (id) DO NOTHING;

-- Verificar se a conta foi criada
SELECT * FROM accounts WHERE id = '123e4567-e89b-12d3-a456-426614174000'::uuid;