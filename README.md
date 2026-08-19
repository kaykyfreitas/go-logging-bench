# Comparativo de Bibliotecas de Log em Go

Estudo reproduzível que compara quatro abordagens de logging em Go, usando **`log` da stdlib como baseline** e medindo impacto em quatro dimensões:

| Critério | O que mede |
|----------|------------|
| **Tamanho da lib** | Quanto cada biblioteca aumenta o binário compilado e quantas dependências traz |
| **Performance** | Latência e alocações por chamada de log em cenários típicos |
| **Funcionalidade** | JSON, níveis, campos estruturados, sampling, integração com ecossistema |
| **Imagem Docker** | Tamanho final em deploy com imagem `scratch` (binário estático) |

**Bibliotecas avaliadas:**

| Alias no repo | Pacote | Tipo |
|---------------|--------|------|
| `stdlog` | [`log`](https://pkg.go.dev/log) | stdlib — texto plano, baseline |
| `slog` | [`log/slog`](https://pkg.go.dev/log/slog) | stdlib — JSON estruturado (Go 1.21+) |
| `zap` | [`go.uber.org/zap`](https://pkg.go.dev/go.uber.org/zap) | externa — alta performance |
| `zerolog` | [`github.com/rs/zerolog`](https://pkg.go.dev/github.com/rs/zerolog) | externa — zero-alocação |

> Resultados abaixo gerados em **2026-08-19** com **Go 1.26.5**, **AMD Ryzen 5 5500U**, **linux/amd64**. O Dockerfile usa `golang:1.26-alpine` (mesma série 1.26).

---

## Estrutura do projeto

```
.
├── examples/              # HTTP servers equivalentes (um por biblioteca)
│   ├── stdlog/main.go
│   ├── slog/main.go
│   ├── zap/main.go
│   └── zerolog/main.go
├── benchmarks/            # Benchmarks de performance (go test -bench)
│   └── logging_bench_test.go
├── docker/
│   └── Dockerfile         # Multi-stage → imagem scratch
├── scripts/
│   ├── measure.sh         # Medição automatizada completa
│   └── plot/main.go       # Parser + gerador de gráficos SVG
├── results/
│   ├── performance.txt    # Saída bruta dos benchmarks
│   ├── binary-size.txt    # Tamanhos de binário e deps
│   ├── docker-size.txt    # Tamanhos das imagens Docker
│   ├── functionality.md   # Matriz detalhada de funcionalidades
│   └── charts/            # Gráficos SVG (gerados por make plot)
├── Makefile
├── go.mod
└── README.md
```

---

## Como reproduzir (Make)

Todo o fluxo — compilação, benchmarks, medições e gráficos — é executado via **Make**.

### Pré-requisitos

| Ferramenta | Necessária para | Verificar |
|------------|-----------------|-----------|
| **Go 1.26+** | compilar, benchmarks, gráficos | `go version` |
| **Make** | todos os targets | `make --version` |
| **Docker** | `make docker` e `make measure` (imagens) | `docker --version` |

### Targets disponíveis

| Comando | O que faz | Artefatos gerados |
|---------|-----------|-------------------|
| `make examples` | Compila os 4 HTTP servers | `dist/stdlog`, `dist/slog`, `dist/zap`, `dist/zerolog` |
| `make bench` | Roda benchmarks + gera gráficos | `results/performance.txt`, `results/charts/*.svg` |
| `make plot` | Regenera gráficos a partir dos `.txt` existentes | `results/charts/*.svg` |
| `make docker` | Constrói 4 imagens scratch | `go-logging-stdlog`, `go-logging-slog`, etc. |
| `make measure` | Executa medição completa (binário + bench + docker + plot) | Tudo em `results/` |
| `make all` | Alias de `make measure` | Idem |
| `make clean` | Remove `dist/` (não apaga `results/`) | — |

### Fluxo recomendado

```bash
# 1. Compilar os exemplos
make examples

# 2. Rodar benchmarks e gerar gráficos
make bench

# 3. (Opcional) Construir imagens Docker
make docker

# 4. Ou executar tudo de uma vez:
make measure
```

**Pipeline completo em um comando:**

```bash
make measure
```

Isso executa, em sequência: build dos binários → contagem de deps → benchmarks → build Docker → geração de gráficos SVG.

**Regenerar apenas os gráficos** (sem rerodar benchmarks):

```bash
make plot
```

### Apêndice — inspecionar um example manualmente

Fora do Make, para ver logs em stdout de um server específico:

```bash
go run ./examples/slog
# Em outro terminal:
curl http://localhost:8080/
curl http://localhost:8080/error
```

---

## O que foi testado

### 1. Examples HTTP (equivalência funcional)

Cada biblioteca implementa o **mesmo HTTP server** em `examples/*/main.go`:

| Endpoint | Comportamento | Campos logados |
|----------|---------------|----------------|
| `GET /` | Responde `200 ok` | `method`, `path`, `status`, `duration_ms`, `request_id` |
| `GET /error` | Responde `500 error` | mesmos campos + `error` |
| Startup | Listen em `:8080` | `msg`, `addr` |

Isso garante que diferenças de binário/imagem vêm da biblioteca, não de código de app diferente. slog, zap e zerolog escrevem JSON em `os.Stdout`; `log` escreve texto plano (não tem JSON nativo). Nenhum example liga sampling.

### 2. Benchmarks de performance

Definidos em [`benchmarks/logging_bench_test.go`](benchmarks/logging_bench_test.go). Output direcionado para `io.Discard` (mede custo da lib, não I/O de disco/rede).

| Cenário | O que simula | Bibliotecas |
|---------|--------------|-------------|
| **Info** | Log simples sem campos | todas |
| **InfoWithFields** | Log com 5 campos (os do request HTTP) | todas |
| **Error** | Log de erro com campo `error` | todas |
| **Contextual** | Logger com campos pré-bound via `With` | slog, zap, zerolog |
| **Disabled** | Chamar `Info` com nível mínimo `Error` (log não emite) | slog, zap, zerolog |

**Parâmetros de execução:**

- `go test -bench=. -benchmem -count=5 ./benchmarks`
- 5 execuções por benchmark; o plotter calcula a **média**
- Métricas coletadas: `ns/op`, `B/op`, `allocs/op`

### 3. Tamanho do binário

- Build: `CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/<lib> ./examples/<lib>`
- Delta calculado vs `stdlog` (baseline)
- Contagem de pacotes: `go list -deps`
- Tamanho de módulos externos no cache Go

### 4. Imagem Docker

- Dockerfile multi-stage em [`docker/Dockerfile`](docker/Dockerfile)
- Build stage: `golang:1.26-alpine` (mesma série do Go local)
- Runtime: `scratch` (somente o binário estático)
- Tamanho medido copiando `/server` de dentro da imagem (`docker cp`), não o tamanho compactado do `docker images`
- 4 imagens: `go-logging-stdlog`, `go-logging-slog`, `go-logging-zap`, `go-logging-zerolog`

---

## Glossário das métricas

Antes dos resultados, o significado de cada métrica comparada:

### Latência (`ns/op` ou `μs/op`)

Tempo médio de **uma chamada de log**. Quanto menor, melhor.

- **`ns/op`** (nanosegundos por operação): usado para valores muito pequenos (ex.: check de nível desabilitado).
- **`μs/op`** (microsegundos por operação): usado para logs estruturados que levam ~2–4 μs.

**Por que `log` parece "mais rápido"?** O benchmark de `log` mede apenas formatação de **texto plano** para `io.Discard` (~80 ns). Não gera JSON nem campos estruturados — comparar esse número com slog/zap/zerolog (~3 μs) não é justo em funcionalidade, apenas mostra o custo de um `Printf` simples.

### Alocação de memória (`B/op` e `allocs/op`)

Quanto de memória no **heap** cada log aloca:

| Métrica | Significado |
|---------|-------------|
| **B/op** | Bytes alocados por operação |
| **allocs/op** | Número de alocações no heap por operação |

**Por que importa:** cada alocação gera trabalho para o **Garbage Collector (GC)**. Em serviços com alto throughput de logs (dezenas/centenas de milhares por segundo), muitas alocações por log aumentam pausas de GC e consumo de CPU.

- **zerolog com 0 B/op e 0 allocs/op** significa que a lib reutiliza buffers internos — é um diferencial real, não ausência de dado.
- Nos gráficos, **barras mínimas (8px) com rótulo `"0"`** representam zero alocações.

### Tamanho no deploy (binário e imagem Docker)

Medimos o **peso da biblioteca no artefato final** de duas formas complementares:

| Métrica | O que é | Como medimos |
|---------|---------|--------------|
| **Binário** | Executável estático do example, compilado no host | `CGO_ENABLED=0 go build -ldflags="-s -w"` |
| **Payload Docker** | O mesmo `/server` dentro da imagem `scratch` | Build em `golang:1.26-alpine` + `docker cp …:/server` |

O **delta vs stdlog** indica quanto cada lib adiciona além do baseline. O baseline já inclui o runtime HTTP (~5.7 MB), então diferenças entre libs são pequenas no total — mas relevantes em edge/IoT ou muitas réplicas.

Com `scratch` o conteúdo da imagem **é** o binário. O tamanho reportado aqui é o arquivo `/server` extraído da imagem (bytes no disco), não o tamanho compactado da layer. Host e imagem Alpine diferem alguns KB (toolchain), mas a **ordem entre bibliotecas é a mesma**.

---

## Resultados

### Tamanho no deploy

#### Binário compilado

![Tamanho do binário por biblioteca](results/charts/binary-size.svg)

| Biblioteca | Tamanho (bytes) | Tamanho (KB) | Delta vs stdlog | Pacotes (deps) |
|------------|----------------:|-------------:|----------------:|---------------:|
| **log (stdlog)** | 5.808.290 | 5.672 | baseline | 185 |
| **zerolog** | 6.037.666 | 5.896 | +224 KB | 192 |
| **log/slog** | 6.095.010 | 5.952 | +280 KB | 190 |
| **zap** | 6.217.890 | 6.072 | +400 KB | 198 |

**Módulos externos baixados:**

| Módulo | Tamanho em cache |
|--------|-----------------:|
| go.uber.org/zap | 1.1 MB |
| github.com/rs/zerolog | 792 KB |
| log / log/slog | 0 (stdlib) |

**Leitura:** **zerolog** adiciona o menor overhead (+224 KB), seguido de **slog** (+280 KB). **zap** adiciona +400 KB. Os quatro examples compilam a mesma superfície HTTP; slog, zap e zerolog emitem JSON em `os.Stdout` (stdlog permanece texto, por limitação da API).

#### Payload na imagem Docker (scratch)

O valor abaixo é o tamanho de `/server` **dentro** da imagem, extraído com `docker cp`. Build no container `golang:1.26-alpine`.

![Tamanho da imagem Docker (scratch)](results/charts/docker-size.svg)

| Biblioteca | Payload (bytes) | Payload (MB) | Delta vs binário local |
|------------|----------------:|-------------:|------------------------|
| **log (stdlog)** | 5.779.618 | 5.78 | −28.672 B |
| **zerolog** | 6.008.994 | 6.01 | −28.672 B |
| **log/slog** | 6.066.338 | 6.07 | −28.672 B |
| **zap** | 6.189.218 | 6.19 | −28.672 B |

**Leitura:** a ordem é a mesma do binário local (stdlog < zerolog < slog < zap). A diferença fixa de 28.672 bytes vem do toolchain Alpine vs host, não da biblioteca. A diferença stdlog → zap no payload é **~410 KB**, alinhada ao delta do binário local (+400 KB).

---

### Performance — latência (logs habilitados)

Tempo para emitir um log JSON com output para `io.Discard`. Eixo em **μs/op**. Apenas **slog**, **zap** e **zerolog** — `log` textual não entra (escala e funcionalidade diferentes).

![Latência — logs habilitados (JSON)](results/charts/latency-enabled.svg)

| Cenário | slog | zap | zerolog |
|---------|-----:|----:|--------:|
| Info (sem campos) | 3.07 μs | 2.91 μs | 2.70 μs |
| Info (5 campos) | 3.90 μs | 3.26 μs | 2.87 μs |
| Error (com error) | 4.22 μs | 3.33 μs | 2.87 μs |
| Contextual (With) | 3.96 μs | 3.29 μs | 2.87 μs |

**Leitura:** com campos, **zerolog** fica estável em ~2,87 μs; **zap** em ~3,3 μs; **slog** em ~3,9–4,2 μs. Sem campos as três ficam próximas (~2,7–3,1 μs), com zerolog à frente.

---

### Performance — latência (nível desabilitado)

Custo de chamar `Info` quando o nível mínimo configurado é `Error` — o log **não é emitido**, mas a lib ainda pode fazer trabalho (montar campos, checar nível). Escala separada em **ns/op**.

![Latência — log que não emite (nível desabilitado)](results/charts/latency-disabled.svg)

| Biblioteca | ns/op | B/op | allocs/op |
|------------|------:|-----:|----------:|
| **slog** | 199.5 | 240 | 5 |
| **zap** | 120.8 | 320 | 1 |
| **zerolog** | **11.9** | 0 | 0 |

**Leitura:** **zerolog** descarta a chamada em ~12 ns sem alocar. **zap** ~121 ns e 1 alloc. **slog** ainda aloca 5 objetos (~200 ns) mesmo sem emitir log — relevante em apps com muitos logs abaixo do nível configurado (ex.: debug em produção com nível `info`).

---

### Performance — alocação de memória

Pressão no GC: quanto cada log aloca no heap.

![Alocação de memória por operação (B/op)](results/charts/alloc-bytes.svg)

![Contagem de alocações por operação (allocs/op)](results/charts/alloc-count.svg)

| Cenário | slog | zap | zerolog |
|---------|------|-----|---------|
| Info (sem campos) | 0 B / 0 allocs | 0 B / 0 allocs | 0 B / 0 allocs |
| Info (5 campos) | 240 B / 5 allocs | 320 B / 1 alloc | **0 B / 0 allocs** |
| Error | 336 B / 7 allocs | 384 B / 1 alloc | **0 B / 0 allocs** |
| Contextual | 240 B / 5 allocs | 320 B / 1 alloc | **0 B / 0 allocs** |

**Leitura:** **zerolog** evita alocações mesmo com campos — seu principal diferencial em hot paths. **zap** aloca 1 objeto por log (~320 B). **slog** aloca 5–7 objetos por log. Barras mínimas com `"0"` no gráfico = zero alocações (comportamento esperado do zerolog).

---

### Performance — `log` textual (baseline, referência)

| Cenário | log (texto) |
|---------|------------:|
| Info (sem campos) | 5.0 ns |
| Info (5 campos) | 79.9 ns / 48 B / 3 allocs |
| Error | 81.2 ns / 48 B / 3 allocs |

> **Nota:** esses números medem formatação de string textual, **sem JSON**. São úteis como referência de custo mínimo de um `Printf`, mas não substituem logs estruturados em produção — parsing downstream seria necessário.

---

### Funcionalidade

Comparação qualitativa. Matriz completa em [`results/functionality.md`](results/functionality.md).

| Critério | log | slog | zap | zerolog |
|----------|:---:|:----:|:---:|:-------:|
| JSON nativo | ❌ | ✅ | ✅ | ✅ |
| Campos estruturados | ❌ | ✅ | ✅ | ✅ |
| Níveis de log | ❌ | ✅ | ✅ | ✅ |
| Zero-alloc hot path | ⚠️ | ❌ | ⚠️ | ✅ |
| Nível desabilitado barato | N/A | ⚠️ | ⚠️ | ✅ |
| Sampling | ❌ | ❌ | ✅ | ✅ |
| slog.Handler compat | ❌ | ✅ | ✅ | ✅ |
| Rotação de arquivos | ❌ | ❌ | ❌ | ❌ |
| Dependências externas | 0 | 0 | sim | sim |
| Console colorido | ❌ | ❌ | ✅ | ✅ |

**Leitura:** **slog** e **zap** lideram em funcionalidades de ecossistema. **zerolog** e **zap** têm sampling nativo. Rotação de arquivo não é nativa em nenhuma — todas usam `io.Writer` externo. **log** serve para casos simples sem requisito de estrutura.

---

## Análise consolidada

### Ranking por critério

| Critério | 1º | 2º | 3º | 4º |
|----------|----|----|----|----|
| Menor binário | log | zerolog | slog | zap |
| Menor imagem Docker | log | zerolog | slog | zap |
| Latência (com campos, JSON) | zerolog | zap | slog | — |
| Menor alocação | zerolog | zap | log* | slog |
| Nível disabled barato | zerolog | zap | slog | — |
| Funcionalidade / ecossistema | slog/zap | zerolog | log | — |
| Sem deps externas | log/slog | — | — | — |
| Curva de aprendizado | log | slog | zerolog | zap |

*\* log é rápido apenas para texto plano, sem JSON.*

### Quando usar cada biblioteca

| Biblioteca | Use quando... | Evite quando... |
|------------|---------------|-----------------|
| **log** | Scripts, protótipos, ferramentas CLI simples | Precisar de JSON, níveis ou campos estruturados |
| **log/slog** | App novo em Go 1.21+, sem requisito extremo de perf, quer stdlib | Throughput > 100k logs/s ou zero-alloc é crítico |
| **zap** | Sampling necessário, API type-safe, equipe já familiarizada | Binário/imagem mínima é prioridade absoluta |
| **zerolog** | Máxima performance, zero-alloc, menor binário entre externas | Preferir API funcional estilo slog/zap |

### Recomendação geral

Para **projetos novos em Go**, comece com **`log/slog`**: zero dependências externas, API moderna, handlers intercambiáveis e bridge OpenTelemetry no contrib (`otelslog`).

Se benchmarks em produção indicarem gargalo de latência ou GC:

- Migre para **zerolog** se zero-alloc e binário menor forem prioridade.
- Migre para **zap** se sampling ou ecossistema maduro forem necessários.

Ambos oferecem adaptadores `slog.Handler` (`zapslog`, `zerolog/slog`), facilitando migração gradual.

---

## Referências

- [log — pkg.go.dev](https://pkg.go.dev/log)
- [log/slog — pkg.go.dev](https://pkg.go.dev/log/slog)
- [go.uber.org/zap](https://pkg.go.dev/go.uber.org/zap)
- [github.com/rs/zerolog](https://pkg.go.dev/github.com/rs/zerolog)
- [Go Blog: Structured Logging with slog](https://go.dev/blog/slog)
