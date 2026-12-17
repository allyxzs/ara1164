# ARA 1164 — Plan para Embarazadas

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Pequeñas estrellas, una semana a la vez.

## Qué hace

Crea un plan gradual semana a semana: los minutos diarios crecen como máximo 10% por semana (tope de 45), cinco días por semana, deteniéndose en la semana 42, con hitos de citas, descanso y preparación.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Demo (fija, sin conexión)

```text
$ ./bin/ara1164 demo
week=12 plan_weeks=8 total_minutes=860 score=55
```

Example input (`exemplo/plano.json`): `{"week": 12, "minutes": 15, "weeksAhead": 8}`

## Cómo ejecutar

```sh
./bin/ara1164 demo
./bin/ara1164 plan exemplo/plano.json
./bin/ara1164 grafico assets/grafico.svg
./bin/ara1164 serve   # http://127.0.0.1:11640
```

## API

GET /api/health, GET /api/demo, POST /api/plan con el JSON de ejemplo. La interfaz web es completa en inglés, portugués y español (selector EN/PT/ES, preferencia guardada en localStorage, inglés por defecto).

## Pruebas

```sh
make check  # pruebas + diff del gráfico determinístico + demo + ejemplo
```

## Privacidad

Local y privado: escucha solo en 127.0.0.1:11640, solo biblioteca estándar, cero dependencias, sin nube, sin telemetría, sin red externa.

## Límites honestos

Límite honesto: esta herramienta local ofrece solo organización general e información en lenguaje sencillo. No sustituye a un profesional de salud, diagnóstico ni tratamiento. Busque atención cualificada ante síntomas, dolor, sangrado, fiebre o urgencia.

## Licencia

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
