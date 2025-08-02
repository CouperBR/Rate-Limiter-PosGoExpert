# Rate Limiter - Documentação

## Como Funciona

O rate limiter controla o número de requisições HTTP permitidas por cliente em um determinado período de tempo. Ele utiliza duas estratégias de identificação:

### 1. Limitação por IP
- Identifica clientes pelo endereço IP
- Aplica limite padrão configurado globalmente
- Considera headers de proxy (X-Forwarded-For, X-Real-IP)

### 2. Limitação por Token
- Identifica clientes pelo header `API_KEY`
- Permite configuração individual por token
- **Prioridade**: Configurações de token sobrepõem as de IP

### Algoritmo de Funcionamento

1. **Extração do Identificador**: IP ou Token do header `API_KEY`
2. **Verificação de Bloqueio**: Consulta se o cliente está temporariamente bloqueado
3. **Incremento do Contador**: Adiciona +1 ao contador de requisições do cliente
4. **Verificação de Limite**: Compara contador atual com limite configurado
5. **Ação**: 
   - Se dentro do limite: **Permite** a requisição
   - Se exceder o limite: **Bloqueia** temporariamente e retorna erro 429

### Resposta de Limite Excedido

**Status Code:** `429 Too Many Requests`

**Payload:**
```json
{
  "error": "you have reached the maximum number of requests or actions allowed within a certain time frame"
}
```

## Configuração

### Variáveis de Ambiente

O rate limiter é configurado através de variáveis de ambiente no arquivo `.env`:

```bash
# Configuração Padrão (aplicada por IP)
RATE_LIMIT_PER_SECOND=10           # Máximo 10 requisições por segundo
RATE_LIMIT_BLOCK_TIME_SECONDS=300  # Bloqueia por 300 segundos (5 minutos)

# Configuração por Token
TOKEN_RATE_LIMITS=abc123:100:60,def456:50:120,token789:200:30

# Redis (Storage)
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# Servidor
SERVER_PORT=8080
```

### Configuração de Tokens

Formato: `TOKEN:RATE_LIMIT:BLOCK_TIME`

**Exemplo:**
```bash
TOKEN_RATE_LIMITS=premium:100:60,basic:30:180,enterprise:500:30
```

**Significado:**
- `premium`: 100 req/s, bloqueia por 60 segundos
- `basic`: 30 req/s, bloqueia por 180 segundos  
- `enterprise`: 500 req/s, bloqueia por 30 segundos

## Exemplos de Requisições

### Requisição Normal (limitada por IP)
```bash
curl http://localhost:8080/
# Usa limite padrão: 10 req/s, bloqueia por 300s
```

### Requisição com Token
```bash
curl -H "API_KEY: abc123" http://localhost:8080/
# Usa limite do token abc123: 100 req/s, bloqueia por 60s
```

### Testando Limite
```bash
for i in {1..15}; do
  curl -w "%{http_code} " http://localhost:8080/
done
```

## Persistência

### Redis
### Memory (Fallback)

### Chaves no Storage

**Formato das chaves:**
- IP: `ip:192.168.1.1`
- Token: `token:abc123`
- Bloqueio: `blocked:ip:192.168.1.1` ou `blocked:token:abc123`