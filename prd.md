# PRD - Autorizador de Transações Financeiras

## 1. Visão Geral

### 1.1 Objetivo
Desenvolver um sistema autorizador de transações financeiras assíncrono, escalável e configurável que processe operações em tempo real, garantindo integridade financeira e conformidade com regras de negócio dinâmicas.

### 1.2 Escopo
Sistema backend responsável por autorizar ou rejeitar transações financeiras de forma assíncrona, com persistência de dados, auditoria completa e arquitetura baseada em eventos.

## 2. Requisitos Funcionais

### 2.1 Processamento de Transações

#### RF001 - Recepção de Transações
- O sistema deve receber solicitações de transação via Apache Kafka
- Cada transação deve conter: ID único, conta origem, valor, tipo de operação, timestamp, metadados adicionais
- Formato de mensagem padronizado (JSON)

#### RF002 - Validação de Conta
- Verificar se a conta existe no sistema
- Validar se a conta está ativa
- Contas inativas não podem ser movimentadas (rejeição automática)

#### RF003 - Controle de Saldo
- Verificar saldo disponível em tempo real
- Garantir que débitos não excedam o saldo disponível

#### RF004 - Autorização de Transação
- Aplicar regras de negócio específicas por tipo de operação. A regras devem ser configuradas no próprio código, permitindo flexibilidade para adicionar novas.
- Retornar status: AUTHORIZED, REJECTED
- Incluir código e descrição do motivo da decisão

### 2.2 Gerenciamento de Contas

#### RF005 - Múltiplas Contas por Cliente
- Um cliente pode possuir múltiplas contas ativas
- Cada conta deve ter identificador único
- Controle independente de saldo por conta

#### RF006 - Status de Conta
- Estados possíveis: ATIVA, INATIVA, BLOQUEADA
- Apenas contas ATIVAS podem processar transações

### 2.3 Regras de Negócio Dinâmicas

#### RF007 - Engine de Regras Configurável
- Sistema de regras flexível e configurável
- Regras específicas por tipo de operação
- Capacidade de adicionar/modificar regras sem redeploy

#### RF008 - Tipos de Operação Suportados
- DEBITO: Retirada de valores
- CREDITO: Depósito de valores  

### 2.4 Auditoria e Rastreabilidade

#### RF009 - Log de Transações
- Registrar todas as transações processadas
- Manter histórico completo de decisões
- Rastreabilidade fim-a-fim

#### RF010 - Eventos de Auditoria
- Publicar eventos para sistemas downstream
- Notificações em tempo real sobre decisões

## 3. Requisitos Não Funcionais

### 3.1 Performance
- **RNF001**: Processar mínimo de 10.000 transações por segundo
- **RNF002**: Latência máxima de 100ms para autorização
- **RNF003**: Disponibilidade de 99.9%

### 3.2 Escalabilidade
- **RNF004**: Arquitetura horizontalmente escalável
- **RNF005**: Particionamento por conta/cliente no Kafka
- **RNF006**: Pool de conexões otimizado com PostgreSQL

### 3.3 Consistência
- **RNF007**: Garantir consistência eventual
- **RNF008**: Prevenção de condições de corrida (race conditions)
- **RNF009**: Controle de concorrência otimista

## 4. Arquitetura Técnica

### 4.1 Stack Tecnológico Recomendado
- **Linguagem**: golang
- **Libs**: gin(for http), confluent-kafka-go(for kafka), database/sql(for postgres), uberfx(for DI), zap(for logging), go-redis(for cache), opentelemetry(for metrics and tracing)
- **Message Broker**: Apache Kafka
- **Banco de Dados**: PostgreSQL 15+
- **Cache**: Redis (opcional para performance)
- **Monitoramento**: Prometheus + Grafana

### 4.2 Componentes Principais

#### Tópicos Kafka
- `transactions.money-movement`: Transações a serem processadas
- `transactions.money-movement-authorized`: Transações autorizadas
- `transactions.money-movement-rejected`: Transações rejeitadas
- `transactions.money-movement-reversed`: Transações revertidas


### 4.4 Fluxo de Autorização

```mermaid
graph TD
    A[Transação Kafka] --> B[Validar Formato]
    B --> C[Verificar Conta]
    C --> D{Conta Ativa?}
    D -->|Não| E[Rejeitar - Conta Inativa]
    D -->|Sim| F[Verificar Saldo]
    F --> G{Saldo Suficiente?}
    G -->|Não| H[Rejeitar - Saldo Insuficiente]
    G -->|Sim| I[Aplicar Regras de Negócio]
    I --> J{Regras OK?}
    J -->|Não| K[Rejeitar - Regra Violada]
    J -->|Sim| L[Autorizar Transação]
    L --> M[Atualizar Saldo]
    M --> N[Persistir Transação]
    N --> O[Publicar Evento]
    E --> P[Log Auditoria]
    H --> P
    K --> P
    O --> P
```

## 5. Regras de Negócio Detalhadas

### 5.1 Regras Básicas
- **RN001**: Contas inativas não podem ser movimentadas
- **RN002**: Saldo não pode ficar negativo em operações de débito
- **RN003**: Transações duplicadas devem ser rejeitadas (mesmo ID)
- **RN004**: Valores devem ser positivos e ter no máximo 2 casas decimais

### 5.3 Regras Configuráveis
O sistema deve permitir configuração de regras através de expressões que podem incluir:
- Horário da transação
- Dia da semana
- Valor da transação  
- Tipo de conta

## 6. Cenários de Teste

### 6.1 Casos de Sucesso
- **CT001**: Débito em conta ativa com saldo suficiente
- **CT002**: Crédito em conta ativa
- **CT003**: Transferência entre contas ativas
- **CT004**: Processamento de múltiplas transações simultâneas

### 6.2 Casos de Rejeição
- **CT005**: Débito em conta inativa
- **CT006**: Débito com saldo insuficiente
- **CT007**: Transação com formato inválido
- **CT008**: Violação de regra de negócio
- **CT009**: Transação duplicada

## 7. Monitoramento e Alertas

### 7.1 Métricas Principais
- Taxa de transações processadas por segundo
- Latência média de autorização
- Taxa de aprovação/rejeição
- Utilização de recursos (CPU, memória, conexões DB)
- Lag do consumidor Kafka

- [ ] Sistema processa transações via Kafka
- [ ] Validações de conta e saldo funcionando
- [ ] Regras de negócio aplicadas corretamente
- [ ] Dados persistidos em PostgreSQL
- [ ] Auditoria completa implementada
- [ ] Monitoramento configurado
- [ ] Documentação técnica completa