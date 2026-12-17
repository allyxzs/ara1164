# ARA 1164 — Pregnancy Plan

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Small stars, one week at a time.

## What it does

Builds a gradual week-by-week plan: daily minutes grow at most 10% per week (capped at 45), five days a week, stopping at week 42, with milestones for appointments, rest and preparation.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (fixed, offline)

```text
$ ./bin/ara1164 demo
week=12 plan_weeks=8 total_minutes=860 score=55
```

Example input (`exemplo/plano.json`): `{"week": 12, "minutes": 15, "weeksAhead": 8}`

## Run

```sh
./bin/ara1164 demo
./bin/ara1164 plan exemplo/plano.json
./bin/ara1164 grafico assets/grafico.svg
./bin/ara1164 serve   # http://127.0.0.1:11640
```

## API

GET /api/health, GET /api/demo, POST /api/plan with the example JSON. The web UI is complete in English, Portuguese and Spanish (EN/PT/ES selector, preference saved in localStorage, English by default).

## Tests

```sh
make check  # tests + deterministic chart diff + demo + example
```

## Privacy

Local and private: binds only to 127.0.0.1:11640, standard library only, zero dependencies, no cloud, no telemetry, no external network.

## Honest limits

Honest limit: this local tool offers general organization and plain-language information only. It does not replace a health professional, diagnosis, or treatment. Seek qualified care for symptoms, pain, bleeding, fever, or urgent concerns.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
