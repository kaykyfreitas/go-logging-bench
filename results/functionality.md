# Matriz de Funcionalidades — Bibliotecas de Log Go

Comparação qualitativa entre `log`, `log/slog`, `zap` e `zerolog`.

## Legenda

| Símbolo | Significado |
|---------|-------------|
| ✅ | Suportado nativamente |
| ⚠️ | Suportado com limitações ou via pacote externo |
| ❌ | Não suportado |

## Tabela comparativa

| Funcionalidade | log (stdlib) | log/slog | zap | zerolog |
|----------------|:------------:|:--------:|:---:|:-------:|
| **Origem** | stdlib | stdlib (Go 1.21+) | Uber (externa) | rs (externa) |
| **Dependências externas** | 0 | 0 | módulo no `go.mod` | módulo no `go.mod` |
| **Saída JSON nativa** | ❌ | ✅ | ✅ | ✅ |
| **Campos estruturados** | ❌ | ✅ | ✅ | ✅ |
| **Níveis de log** | ❌ (manual) | ✅ | ✅ | ✅ |
| **Logger contextual (With)** | ❌ | ✅ | ✅ | ✅ |
| **Integração context.Context** | ❌ | ✅ (`InfoContext`, handlers) | ⚠️ (`zapctx` / wrappers) | ⚠️ (`zerolog.Ctx`) |
| **API type-safe** | ❌ | ⚠️ (`slog.Attr` + `Any`) | ✅ (`zap.Field`) | ⚠️ (chain, tipos explícitos) |
| **Zero alocação (hot path)** | ⚠️ (texto plano) | ❌ | ⚠️ (1 alloc com campos) | ✅ |
| **Check de nível barato (disabled)** | N/A | ⚠️ (ainda aloca Attrs) | ⚠️ (ainda constrói Fields) | ✅ (event no-op) |
| **Caller / stack trace** | ⚠️ (`Lshortfile`) | ✅ (`AddSource`) | ✅ | ✅ |
| **Sampling** | ❌ | ❌ | ✅ | ✅ (`Sampler`) |
| **Hooks / middleware** | ❌ | ✅ (`Handler`) | ✅ (`zapcore.Core`) | ✅ (`Hook`) |
| **Console colorido** | ❌ | ❌ (handlers de terceiros) | ✅ (`DevelopmentConfig`) | ✅ (`ConsoleWriter`) |
| **Rotação de arquivos** | ❌ (`io.Writer` externo) | ❌ (`io.Writer` / handler externo) | ❌ (`io.Writer` externo, ex. lumberjack) | ❌ (`io.Writer` externo) |
| **Integração OpenTelemetry** | ❌ | ⚠️ (contrib `otelslog`) | ⚠️ (contrib) | ⚠️ (contrib) |
| **Compatibilidade slog.Handler** | ❌ | ✅ | ✅ (`zapslog`) | ✅ (`zerolog/slog`) |
| **Curva de aprendizado** | Baixa | Média | Média-alta | Média |
| **Documentação / ecossistema** | Básica | Crescendo (stdlib) | Maduro | Maduro |

Números de performance da última rodada estão no [README](../README.md) e em [`performance.txt`](performance.txt); esta matriz é qualitativa.

## Detalhamento por biblioteca

### log (stdlib) — baseline

- Logger minimalista, presente desde Go 1.0.
- Formato textual; `SetFlags` controla data, hora e caller (`Lshortfile`).
- Sem níveis, sem JSON, sem campos estruturados nativos.
- Ideal para scripts, protótipos e ferramentas CLI simples.
- **Limitação principal:** não produz logs estruturados; parsing exige regex ou heurísticas.

### log/slog — stdlib estruturado

- Introduzido no Go 1.21.
- Handlers intercambiáveis (`JSONHandler`, `TextHandler`, custom).
- Context via `InfoContext` / `Log` com `context.Context`.
- API baseada em pares chave-valor (`slog.String`, `slog.Int`, etc.).
- **Limitação principal:** performance inferior a zap/zerolog; aloca memória mesmo em logs desabilitados se os `Attr` forem construídos na chamada.

### zap — Uber

- Projetado para alta performance e baixa alocação em produção.
- Duas APIs: `Logger` (type-safe, poucas allocs) e `SugaredLogger` (flexível, com mais alloc).
- Sampling nativo (`NewProduction` liga sampling por padrão; neste estudo o example usa `zapcore` sem sampling, para equivalência).
- **Limitação principal:** maior impacto no tamanho do binário entre as quatro; API mais verbosa que zerolog. Rotação de arquivo não é nativa — usa qualquer `WriteSyncer`.

### zerolog — rs

- Foco em zero-alocação via API encadeada (fluent/chained).
- JSON como formato primário; `ConsoleWriter` para desenvolvimento.
- Sampling via `Logger.Sample` / `zerolog.Sampler`.
- Check de nível extremamente barato (event disabled é no-op).
- **Limitação principal:** API encadeada pode ser menos legível para quem prefere chamadas funcionais.

## Cenários de uso recomendados

| Cenário | Recomendação |
|---------|-------------|
| Script CLI simples | `log` |
| App novo sem requisito extremo de perf | `slog` |
| Microserviço com alto throughput de logs | `zerolog` ou `zap` |
| Sampling nativo + API type-safe | `zap` |
| Imagem Docker mínima com logs estruturados | `zerolog` |
| Migração gradual para slog | `zap` (`zapslog`) ou `zerolog` (`zerolog/slog`) |
