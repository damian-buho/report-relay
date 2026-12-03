<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT
pf-cli-managed: yes
-->

<!-- textlint-disable terminology,common-misspellings -->

[English](../../README.md) · [Українська](../uk/README.md)

# Report Relay

Report Relay acepta los informes de seguridad que envían los navegadores y los servidores de correo — lotes de Reporting API, cuerpos heredados de report-uri de CSP, registros de errores de red e informes SMTP TLS — y emite un registro de log de OpenTelemetry por informe, de modo que aterrizan en la pila existente de Loki, Tempo y Grafana en lugar de un recolector distinto por tipo de informe.

[![Stand with Ukraine](https://raw.githubusercontent.com/vshymanskyy/StandWithUkraine/main/badges/StandWithUkraine.svg)](https://damian-buho.github.io/support-ukraine/) [![Projectfile inside](https://badges.kiota.ch/static/v1?label=projectfile&message=inside&labelColor=0d0d0d&color=8c6723&style=flat-square)](https://projectfile.org) [![License](https://badges.kiota.ch/static/v1?label=license&message=MIT&color=1e5913&style=flat-square)](../../LICENSE) [![Cosign](https://badges.kiota.ch/static/v1?label=cosign&message=enabled&color=1e5913&style=flat-square)](https://docs.sigstore.dev/cosign/verifying/verify/) ![ClamAV scanned](https://badges.kiota.ch/static/v1?label=clamav&message=scanned&color=1877aa&style=flat-square) [![PRs welcome](https://badges.kiota.ch/static/v1?label=PRs&message=welcome&color=1e5913&style=flat-square)](CONTRIBUTING.md) [![REUSE compliance](https://api.reuse.software/badge/codeberg.org/damian-buho/report-relay)](https://api.reuse.software/info/codeberg.org/damian-buho/report-relay)

![Project status](https://badges.kiota.ch/static/v1?label=status&message=experimental&color=1d63ed&style=flat-square) [![Last commit on kiota.ch](https://badges.kiota.ch/gitea/last-commit/damian-buho/report-relay?gitea_url=https://kiota.ch&label=last%20commit%20on%20kiota.ch&style=flat-square)](https://kiota.ch/damian-buho/report-relay) [![Last commit on Codeberg](https://badges.kiota.ch/gitea/last-commit/damian-buho/report-relay?gitea_url=https://codeberg.org&label=last%20commit%20on%20Codeberg&style=flat-square)](https://codeberg.org/damian-buho/report-relay) [![Last commit on GitHub](https://badges.kiota.ch/github/last-commit/damian-buho/report-relay?label=last%20commit%20on%20GitHub&style=flat-square)](https://github.com/damian-buho/report-relay)

[![Publish pipeline on GitHub](https://github.com/damian-buho/report-relay/actions/workflows/published.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/report-relay/actions) [![Vulnerability audit on GitHub](https://github.com/damian-buho/report-relay/actions/workflows/audited.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/report-relay/actions) [![Dependency freshness on GitHub](https://github.com/damian-buho/report-relay/actions/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/report-relay/actions) [![Analysis sweep on GitHub](https://github.com/damian-buho/report-relay/actions/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/report-relay/actions)

[![Publish pipeline on kiota.ch](https://kiota.ch/damian-buho/report-relay/badges/workflows/published.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/report-relay/actions) [![Vulnerability audit on kiota.ch](https://kiota.ch/damian-buho/report-relay/badges/workflows/audited.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/report-relay/actions) [![Dependency freshness on kiota.ch](https://kiota.ch/damian-buho/report-relay/badges/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/report-relay/actions) [![Analysis sweep on kiota.ch](https://kiota.ch/damian-buho/report-relay/badges/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/report-relay/actions)

## Características

- Un colector lento nunca ralentiza a un navegador
- Informes de incidentes IODEF de CAA
- Informes de Cross-Origin-Embedder-Policy
- Se integra sin cambios en una instalación de OpenTelemetry
- Informes de Cross-Origin-Opener-Policy
- Informes de fallos del navegador
- Informes heredados de CSP report-uri
- Informes de infracciones de Content Security Policy
- Informes de obsolescencia
- Informes de infracciones de Document Policy
- Informes de infracciones de Expect-CT
- Una entrada pública, protegida por defecto
- Informes de fallos de validación de pines HPKP
- Informes de infracciones de Subresource Integrity
- Informes de intervención del navegador
- Informes de Network Error Logging
- Una entrada para todos los informes que puede enviar un sitio
- Informes de infracciones de Permissions Policy
- Informes SMTP TLS
- Informes de erratas de tus lectores
- Un tipo de informe que nadie ha definido todavía se conserva igualmente

También hereda las características de B19 / Ubuntu; consulta [Características](FEATURES.md) para ver la lista completa.

## Inicio rápido

Guarda esto como `compose.yaml`:

```yaml
---
# SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
#
# SPDX-License-Identifier: MIT

# .compose/example.yaml — generated by `pf-bridge compose` from org.projectfile.deploy. DO NOT EDIT: regenerate it instead.
# pf-cli-managed: yes

services:
  relay:
    # primary ref of org.projectfile.sinks
    image: docker.io/damianbuho/report-relay:latest
    # shape scalable ← org.projectfile.deploy.default.relay.shape
    restart: "unless-stopped"
    # secure default; org.projectfile.bridge.compose.example.read-only: false disables
    read_only: true
    # secure default
    cap_drop: [ALL]
    # secure default
    security_opt: [no-new-privileges:true]
    tmpfs:
      # a quarter of the memory, size small ← org.projectfile.deploy.default.relay.size
      - /tmp:size=256m
      # an eighth of the memory, size small ← org.projectfile.deploy.default.relay.size
      - /run/b19:size=128m
    deploy:
      resources:
        limits:
          # size small ← org.projectfile.deploy.default.relay.size
          cpus: "1.0"
          # size small ← org.projectfile.deploy.default.relay.size
          memory: 1g
    healthcheck:
      # org.projectfile.health.combined
      test: ["CMD", "healthcheck.d"]
    # org.projectfile.health.stop-timeout plus 10s
    stop_grace_period: 30s
    ports:
      # org.projectfile.deploy.default.relay.offers.admin, to operators
      - "127.0.0.1:8081:8081"
    labels:
      # org.projectfile.deploy.default.relay.offers.intake, to everyone at ${domain}
      traefik.enable: "true"
      # org.projectfile.deploy.default.relay.offers.intake, to everyone at ${domain}
      traefik.http.routers.relay-intake.rule: "Host(`${DOMAIN:?DOMAIN is required}`)"
      # org.projectfile.deploy.default.relay.offers.intake, to everyone at ${domain}
      traefik.http.routers.relay-intake.entrypoints: "websecure"
      # org.projectfile.deploy.default.relay.offers.intake, to everyone at ${domain}
      traefik.http.routers.relay-intake.tls: "true"
      # org.projectfile.deploy.default.relay.offers.intake, to everyone at ${domain}
      traefik.http.routers.relay-intake.service: "relay-intake"
      # org.projectfile.deploy.default.relay.offers.intake, to everyone at ${domain}
      traefik.http.services.relay-intake.loadbalancer.server.port: "8080"
```

Después, arráncalo con `docker compose up --detach`.

## Qué entrega este proyecto

- **Ejecutable** `report-relay` — comando `report-relay`
- **Imagen de contenedor** `ghcr.io/damian-buho/report-relay:latest`
- **Imagen de contenedor** `damianbuho/report-relay:latest`
- **Servicio** `relay` — escucha en `8080 (intake)`, `8081 (admin)` — Recepción de informes y endpoints de salud

## Instalación

### Imagen de contenedor

Descarga la imagen de contenedor publicada:

#### Descargar de GHCR — linux/amd64, linux/arm64

```sh
docker pull ghcr.io/damian-buho/report-relay:latest
```

#### Descargar de DockerHub — linux/amd64

```sh
docker pull damianbuho/report-relay:latest
```

Las versiones estables también publican las etiquetas `X.Y.Z`, `X.Y` y `X`: descarga el nivel de precisión que quieras fijar.

Si los registros anteriores no están disponibles, descarga desde el origen:

#### Descargar de Kiota — linux/amd64

```sh
docker pull kiota.ch/damian-buho/report-relay:latest
```

### Binario precompilado

Descarga el binario precompilado para tu plataforma desde las versiones de GitHub:

```sh
mkdir -p ~/.local/bin
curl --fail --location --output ~/.local/bin/report-relay https://github.com/damian-buho/report-relay/releases/latest/download/report-relay-linux-$(uname -m)
chmod +x ~/.local/bin/report-relay
~/.local/bin/report-relay --help
```

Publicado para: `linux/amd64`, `linux/arm64`, `linux/riscv64`

Para desinstalarlo, borra ese único archivo: `rm ~/.local/bin/report-relay`.

## Uso

Ejecuta el servicio en segundo plano, publicando sus puertos:

### Desde GHCR

```sh
docker run --detach --publish 8080:8080/tcp --publish 8081:8081/tcp ghcr.io/damian-buho/report-relay:latest
```

### Desde DockerHub

```sh
docker run --detach --publish 8080:8080/tcp --publish 8081:8081/tcp damianbuho/report-relay:latest
```

Después, comprueba que responde:

```sh
curl http://localhost:8081/healthz
```

## Compilación

Clona el repositorio con sus submódulos:

```sh
git clone --recurse-submodules https://codeberg.org/damian-buho/report-relay report-relay && cd report-relay
```

Construye la imagen de contenedor en local:

```sh
make container-build
```

- [Referencia del Makefile](../how-to/MAKEFILE.md)

Ejecuta `make` sin argumentos para el destino predeterminado; ejecuta `make help` para listar todos los destinos.

Para el bucle de desarrollo local, `make dev-container` levanta el dev-container.

Puntos de entrada de la canalización:

- `make analyzed` — Ejecuta el análisis pesado (pruebas de mutación, benchmarks)
- `make audited` — Vuelve a escanear las dependencias fijadas y los artefactos publicados en busca de vulnerabilidades nuevas
- `make check-outdated` — Informa de cada dependencia fijada que va por detrás de su versión upstream
- `make release-is-ready` — Ejecuta localmente el pipeline pseudo-CI — compila, prueba y escanea, sin publicar

## Documentación

- [Collect typo reports from your site](../how-to/typo-reports.md)

## Políticas

- [Cómo contribuir](CONTRIBUTING.md)
- [Política de seguridad](SECURITY.md)
- [Cómo obtener ayuda](SUPPORT.md)
- [Código de conducta](CODE_OF_CONDUCT.md)
- [Política sobre IA y LLM](AI_POLICY.md)

## Enlaces

- [Especificación de Projectfile](https://projectfile.org)

## Licencia

Este proyecto se publica bajo la licencia MIT — consulta el archivo [LICENSE](../../LICENSE) para más detalles.

<!-- textlint-enable -->
