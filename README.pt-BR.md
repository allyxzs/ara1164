# ARA 1164 — Plano de Gestantes

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Pequenas estrelas, uma semana de cada vez.

## O que faz

Monta um plano gradual semana a semana: os minutos diários crescem no máximo 10% por semana (teto de 45), cinco dias por semana, parando na semana 42, com marcos de consultas, descanso e preparo.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (fixa, offline)

```text
$ ./bin/ara1164 demo
week=12 plan_weeks=8 total_minutes=860 score=55
```

Example input (`exemplo/plano.json`): `{"week": 12, "minutes": 15, "weeksAhead": 8}`

## Como rodar

```sh
./bin/ara1164 demo
./bin/ara1164 plan exemplo/plano.json
./bin/ara1164 grafico assets/grafico.svg
./bin/ara1164 serve   # http://127.0.0.1:11640
```

## API

GET /api/health, GET /api/demo, POST /api/plan com o JSON de exemplo. A interface web é completa em inglês, português e espanhol (seletor EN/PT/ES, preferência salva em localStorage, inglês padrão).

## Testes

```sh
make check  # testes + diff do gráfico determinístico + demo + exemplo
```

## Privacidade

Local e privado: escuta só em 127.0.0.1:11640, só biblioteca padrão, zero dependências, sem nuvem, sem telemetria, sem rede externa.

## Limites honestos

Limite honesto: esta ferramenta local oferece apenas organização geral e informação em linguagem simples. Não substitui profissional de saúde, diagnóstico ou tratamento. Procure atendimento qualificado em caso de sintomas, dor, sangramento, febre ou urgência.

## Licença

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
