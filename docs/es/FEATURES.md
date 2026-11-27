<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT
-->

<!-- textlint-disable terminology,common-misspellings -->

[English](../FEATURES.md) · [Українська](../uk/FEATURES.md)

# Características

## Características del proyecto

### Un colector lento nunca ralentiza a un navegador

- La entrada responde en cuanto un informe se valida y se encola, nunca después de la exportación, así que un colector detenido cuesta informes y no cargas de página.
- La cola de exportación tiene tamaño acotado: si se llena, descarta y cuenta en lugar de crecer sin límite.
- Las exportaciones reintentan con retroceso exponencial y dispersión bajo un plazo total, así que un colector muerto retrasa el apagado una cantidad acotada y nada más.
- Un apagado ordenado drena la cola dentro de un plazo configurado; `/healthz` y `/readyz` viven en un puerto de administración aparte del público.

### Informes de incidentes IODEF de CAA

- Acepta informes de incidentes IODEF del RFC 7970, los que las autoridades de certificación envían a una dirección `iodef` de CAA, como XML en `application/iodef+xml`, `application/xml` o `text/xml`.
- Un incidente se convierte en un registro del dominio `cert`, identificado por su identificador de incidente.
- Los cuerpos XML con declaraciones DTD se rechazan, y los límites de profundidad y tamaño se aplican al XML igual que al JSON.

### Informes de Cross-Origin-Embedder-Policy

- Acepta informes `coep`, tanto aplicados como solo de informe, un registro por informe.
- Los nombres `coep` y `coep-violation` que han usado los navegadores se unifican en un solo tipo, así una consulta no tiene que saber cuál se envió.

### Se integra sin cambios en una instalación de OpenTelemetry

- La configuración es primero por entorno bajo `REPORT_RELAY_*`, y el exportador lee las variables estándar `OTEL_EXPORTER_OTLP_*`, así que no hace falta ningún bloque de cliente a medida.
- Sin ningún punto de envío `OTEL_EXPORTER_OTLP_*` configurado, cada registro va a la salida estándar como JSON, así que el relé funciona sin ningún recolector.
- El servicio informa sobre sí mismo por el mismo canal: informes recibidos, aceptados y descartados, cada descarte etiquetado con el motivo que lo causó.
- Los registros estructurados en JSON llevan la variable detrás de cada decisión, así que un operador lee por qué se descartó un informe en la propia línea de log.
- Se publica como binario precompilado para Linux en amd64, arm64 y riscv64 junto a la imagen, así que funciona en un equipo sin entorno de contenedores.

### Informes de Cross-Origin-Opener-Policy

- Acepta informes `coop`, tanto aplicados como solo de informe, un registro por informe.
- Un informe sin su disposición, política efectiva o tipo se rechaza y se cuenta en lugar de exportarse a medias.

### Informes de fallos del navegador

- Acepta informes `crash` de la Reporting API, un registro por fallo.
- El cuerpo llega intacto, así el motivo del fallo que el navegador decide revelar se puede consultar tal como se envió.

### Informes heredados de CSP report-uri

- Acepta los cuerpos `application/csp-report` que envían los navegadores anteriores a la Reporting API.
- El cuerpo heredado se normaliza a la forma de Reporting API y al mismo tipo `csp-violation`, así una sola consulta cubre ambos mecanismos.
- La URL de la página se toma del propio informe, así los registros siguen siendo seleccionables por sitio.

### Informes de infracciones de Content Security Policy

- Acepta los informes `csp-violation` que los navegadores actuales envían mediante la Reporting API, un registro por infracción.
- Un informe que no nombra documento, directiva ni recurso bloqueado se rechaza y se cuenta, así un emisor mal formado nunca llega al recolector.
- Las cadenas de consulta y los fragmentos se eliminan de las URL que contiene, porque la URL de un informe suele llevar un token.

### Informes de obsolescencia

- Acepta informes `deprecation`, que indican qué función obsoleta del navegador siguen usando tus páginas.
- Un informe sin su identificador y mensaje se rechaza y se cuenta, así cada registro es uno sobre el que se puede actuar.

### Informes de infracciones de Document Policy

- Acepta informes `document-policy-violation`, un registro por infracción.
- Un informe sin su identificador de política y disposición se rechaza y se cuenta, así un registro siempre dice qué política se activó y si se aplicó.

### Informes de infracciones de Expect-CT

- Acepta informes Expect-CT del RFC 9163, que indican cuándo un certificado falló la comprobación de Certificate Transparency de un navegador.
- El nombre de host que falla es el sitio del registro, así que un informe que no nombra ninguno se rechaza y se cuenta.

### Una entrada pública, protegida por defecto

- Todas las protecciones están activas por defecto: límite del cuerpo, límite de peticiones por cliente, lista blanca de tipos de contenido, límites de profundidad y longitud de arreglos, y validación de esquema por tipo.
- Se eliminan las cadenas de consulta y los fragmentos de las URL que trae un informe, porque una URL de informe suele llevar un token; un conmutador los conserva cuando necesitas el valor completo.
- Nunca se exporta nada sin validar: un informe que el servicio no puede leer se cuenta con su motivo y se descarta.
- Se responde al preflight CORS de los métodos de envío, con lista blanca de orígenes opcional; sin configurar vale cualquier origen, porque el envío es entre orígenes por naturaleza.
- Detrás de un proxy inverso, la cadena reenviada solo se acepta desde redes proxy de confianza (`REPORT_RELAY_TRUST_PROXY` más `REPORT_RELAY_TRUSTED_PROXIES`), así una llamada directa no puede elegir su propio cubo de límite forjando una cabecera.

### Informes de fallos de validación de pines HPKP

- Acepta informes de fallo de pines de clave pública del RFC 7469, que no tienen tipo de medio propio y llegan como `application/json` simple.
- Solo se admite un cuerpo con la forma completa de un fallo de pines, así el punto de conexión JSON no es una puerta abierta a cargas arbitrarias.

### Informes de infracciones de Subresource Integrity

- Acepta informes `integrity-violation`, que indican cuándo un script u hoja de estilo falló su comprobación de integridad y se bloqueó.
- Un informe que no nombra documento ni recurso bloqueado se rechaza y se cuenta.
- Las cadenas de consulta y los fragmentos se eliminan de las URL que contiene, porque la URL de un informe suele llevar un token.

### Informes de intervención del navegador

- Acepta informes `intervention`, que indican cuándo un navegador modificó tu página por motivos de rendimiento, seguridad o experiencia de usuario.
- Un informe sin su identificador y mensaje se rechaza y se cuenta, así cada registro es uno sobre el que se puede actuar.

### Informes de Network Error Logging

- Acepta informes `network-error`, que indican cuándo visitantes reales no lograron llegar a tu sitio: fallos de DNS, TCP, TLS y HTTP vistos desde su lado.
- Los nombres `nel` y `networkerror` se unifican en un solo tipo, así una consulta no tiene que saber cuál se envió.
- Un informe sin su fase y tipo de error se rechaza y se cuenta.

### Una entrada para todos los informes que puede enviar un sitio

- Todos los formatos de esta lista llegan a un único punto de conexión y se enrutan por su tipo de contenido, así no hay que desplegar un recolector por cada tipo de informe.
- Un POST se convierte en un registro de log por informe, listo para la pila de Loki, Tempo y Grafana que ya usas: una consulta nunca ve un lote entero como una sola línea.
- Cada registro se puede seleccionar por su tipo de informe y por el sitio del que vino, así que un panel filtra por `event_name` y `report.url_host` sin tocar una línea.
- Cada formato tiene su propio interruptor, así que una entrada que no usas se puede rechazar mientras el resto sigue funcionando.

### Informes de infracciones de Permissions Policy

- Acepta informes `permissions-policy-violation`, el nombre anterior `feature-policy-violation` y los informes `potential-permissions-policy-violation`.
- Un informe sin su identificador de política y disposición se rechaza y se cuenta, así un registro siempre dice qué política se activó y si se aplicó.

### Informes SMTP TLS

- Acepta informes TLS-RPT del RFC 8460 de servidores de correo, en JSON simple o gzip, y los archiva en el dominio `mail` junto a los informes de navegador.
- Un informe individual se convierte en un registro por fallo; uno agregado, en un registro por tipo de resultado, con su recuento de sesiones fallidas.
- Un cuerpo gzip se limita después de descomprimirlo, así una subida pequeña no puede expandirse más allá del límite de cuerpo.

### Informes de erratas de tus lectores

- Los lectores informan de una errata en tu sitio con Ctrl+Enter, y el informe llega junto a tus informes de seguridad en el dominio `content`.
- Cada informe enlaza directamente con la errata resaltada en la página, de modo que un clic en Grafana la muestra en contexto.
- El texto libre del lector se limita a un conjunto fijo de campos cortos, por lo que no puede aumentar tus etiquetas ni tu almacenamiento.
- Un solo interruptor desactiva la recepción y el resto del relay sigue funcionando. Consulta [Recopilar informes de erratas de tu sitio](../how-to/typo-reports.md).

### Un tipo de informe que nadie ha definido todavía se conserva igualmente

- La Reporting API es una lista abierta, así que un tipo que esta versión nunca ha visto se acepta con su cuerpo intacto en lugar de descartarse.
- Un tipo que no es seguro como etiqueta se agrupa como `unknown`, y la grafía original del emisor queda en el cuerpo del registro.

## Heredado de B19 / Ubuntu

### Caché APT persistente entre compilaciones

- Las cachés de paquetes e índices de APT sobreviven entre compilaciones mediante montajes de caché de BuildKit, con clave por serie de Ubuntu y arquitectura.
- Las compilaciones repetidas reutilizan los paquetes descargados en lugar de volver a descargarlos.
- Proxy opcional de caché APT en LAN, se activa con `M6E_APT_CACHE_HOST`.

### Gestión de procesos de servicio con enrutado de logs (b19-exec)

- Los procesos de larga duración (demonios, servidores) tienen stdout y stderr enrutados automáticamente a través del logger estructurado.
- Cada señal llega al servicio exactamente una vez, así `docker stop` lo termina de forma elegante y se conservan sus últimas líneas de log.
- Los niveles de log de los flujos stdout y stderr se configuran de forma independiente.
- Varios demonios comparten un contenedor: cada línea lleva la etiqueta de su demonio, se detienen en orden inverso al de arranque y un demonio obligatorio que falla detiene el contenedor para que actúe la política de reinicio.
- El modo passthrough entrega el log propio del servicio al recolector byte a byte, así los parsers hechos para ese demonio siguen coincidiendo.

### Descargas de artefactos con caché y verificación de integridad (b19-fetch)

- Todas las descargas externas pasan por una caché de tres niveles: directorio local `.fetch/`, caché persistente de BuildKit y luego upstream vía aria2c con hasta 16 conexiones.
- Verificación SHA-512 opcional en cada nivel; un hash que no coincide provoca caída al siguiente nivel en lugar de fallo.
- El modo offgrid bloquea todas las descargas por completo, fallando rápido con un error claro si se produce un fallo de caché.
- Admite un proxy de near-cache para compilaciones solo-LAN que pasan por un proxy de caché.

### Ejecución de comandos temporizada con informe de fallos (b19-run)

- Cualquier comando puede envolverse para obtener medición automática del tiempo transcurrido e informe de éxito o fallo.
- La salida correcta solo es visible en niveles de verbosidad mayores; la salida de fallo siempre se muestra.
- En modo debug, la salida del comando se transmite en vivo en lugar de almacenarse en búfer.

### Inicialización de una sola vez (bootstrap.d)

- Las tareas de configuración únicas (migraciones de base de datos, creación del usuario administrador, init de directorios) se ejecutan solo en el primer arranque del contenedor.
- Idempotencia automática: los scripts completados no vuelven a ejecutarse jamás, ni siquiera entre reinicios del contenedor.
- Los scripts fallidos se reintentan en el siguiente arranque; los exitosos quedan bloqueados.
- El estado puede resetearse limpiando un volumen, lo que dispara un re-bootstrap completo.
- Las imágenes derivadas añaden sus propios scripts de init dejándolos caer en un directorio.

### Hooks de compilación modulares (build.d)

- Toda la lógica de compilación de la imagen vive en scripts de shell numerados en lugar de comandos `RUN` inline en el Dockerfile.
- Los hooks se organizan en fases `pre/on/post` y se autodescubren por el nombre de etapa pasado a `build-stage`.
- El ámbito reservado `always/{pre,post}` enmarca cada etapa, se llame como se llame, de modo que la configuración transversal se escribe una vez en lugar de por etapa.
- Los hooks heredables se propagan a las imágenes derivadas automáticamente vía superposición de capas de Docker: las derivadas obtienen gratis la lógica de compilación del padre.
- Los hooks no heredables se limpian tras su ejecución para evitar que se filtren en etapas posteriores.

### Autoridades de certificación comprometidas desconfiadas antes que upstream

- Los certificados listados por huella SHA-256 se eliminan del almacén de confianza del sistema durante la construcción, antes de que la distribución publique su propia corrección.
- Una sola lista sirve a todo el linaje de imágenes, y `b19-ca-distrust bundle` recorta con ella cualquier paquete PEM incluido.
- Incluye la desconfianza de los intermedios de eMudhra cuyas claves privadas pueden recuperarse (octubre de 2026), junto con sus firmas cruzadas y raíces.
- Las imágenes derivadas añaden huellas con una variable o un archivo, y `B19_CA_DISTRUST_ENABLED=false` desactiva el recorte. [Guía](https://codeberg.org/b19/ubuntu/src/branch/main/docs/how-to/use-ca-distrust.md)

### Detección automática del número de CPUs (NUMPROCS)

- Las CPUs disponibles se detectan automáticamente con la downward API de Kubernetes, cgroups v2 o `nproc` como respaldo.
- El recuento detectado está disponible como `NUMPROCS` durante toda la compilación y el runtime, y se usa para compilación paralela, renderizado de plantillas y ejecución de tests.
- Elimina los recuentos de jobs hardcodeados y garantiza un paralelismo consistente entre Docker, Kubernetes y CI.

### Gestión declarativa de dependencias (b19-deps)

- Los metadatos de dependencias externas (URL, versión, hash SHA-512) se guardan como archivos de texto plano, completamente separados de los scripts de compilación.
- Admite descargas específicas por arquitectura, series multiversión y rutas de componentes anidadas.
- Las dependencias se autodescubren al parsear el Makefile: añade archivos al directorio correcto y la compilación los recoge sin declaraciones manuales.
- `make fetch` predescarga todo para compilaciones offline; los cambios de versión disparan un re-fetch y una actualización de hashes automáticos.

### Sistema de arranque conectable (entrypoint.d)

- Cada arranque de contenedor pasa por una secuencia de hooks numerados: configuración de señales, carga de secretos, detección de CPU, validación de puertos, renderizado de plantillas, bootstrap y arranque del servicio.
- Los comandos ad hoc (`docker run img command`) saltan automáticamente parte de la cadena de arranque y se ejecutan directamente.
- Tanto los hooks individuales como el entrypoint completo pueden omitirse en runtime mediante variables de entorno, sin reconstruir la imagen.
- Las imágenes derivadas sobrescriben un único hook (slot 5000) para lanzar su servicio; todo lo demás se hereda.

### Conmutadores de funcionalidades para todos los subsistemas

- Cada subsistema mayor (entrypoint, healthchecks, bootstrap, tests, secrets, validación de puertos, i18n, shell hooks) puede desactivarse en runtime mediante variables de entorno.
- Los hooks individuales del entrypoint, del bootstrap y de las comprobaciones de salud pueden omitirse por nombre sin desactivar el subsistema entero.
- No hace falta reconstruir la imagen: los conmutadores son solo de runtime.

### Monitorización de estado integrada (healthcheck.d)

- Healthcheck nativo de Docker heredado por todas las imágenes derivadas sin configuración extra, más una respuesta de liveness aparte para Kubernetes: una dependencia lenta solo saca el contenedor de la rotación, y solo un proceso muerto lo reinicia.
- Las comprobaciones de salida son opcionales: un contenedor que nunca llega a internet no lleva ninguna comprobación que un tercero pueda hacer fallar, mientras que uno cuyo trabajo es internet se marca como no disponible en cuanto el exterior desaparece.
- Funciona igual sin conexión que en línea: las comprobaciones de salida se retiran automáticamente en modo offgrid.
- Añadir una comprobación es dejar caer un script en un directorio, no escribir configuración de Docker.
- Las comprobaciones pesadas o con límite de peticiones se ejecutan cada hora en segundo plano, de modo que un escaneo lento nunca agota el tiempo del healthcheck ni consume un límite de peticiones.

Consulte [use-healthcheck.d](https://codeberg.org/b19/ubuntu/src/branch/main/docs/how-to/use-healthcheck.d.md) para la lista de comprobaciones, la numeración de slots y la configuración.

### Salida de shell multilingüe (b19-i18n)

- Todos los mensajes de log y la salida de scripts orientados al usuario son traducibles vía GNU gettext.
- Trae de fábrica inglés, español (`es_CL`) y ucraniano (`uk_UA`).
- Las imágenes derivadas heredan automáticamente todas las traducciones del padre; solo las cadenas nuevas o sobrescritas necesitan traducción.
- Las traducciones se compilan en tiempo de compilación sin coste en runtime.

### Seguimiento del linaje de la imagen

- Cada imagen registra sus metadatos de compilación (namespace, proyecto, versión, imagen base) en un archivo de linaje durante la compilación.
- Las imágenes derivadas encadenan el linaje de su padre, produciendo una cadena de procedencia completa desde la base hasta la actual.
- Toda la cadena de linaje se registra al arrancar (verbosidad debug) y puede leerse del archivo en cualquier momento, lo que facilita rastrear a partir de qué se construyó un contenedor en ejecución.

### Logging estructurado con filtro por nivel (b19-log)

- Toda la salida del contenedor pasa por un logger con niveles y cuatro umbrales: error, warn, info, debug.
- Los mensajes por debajo de la verbosidad configurada se descartan silenciosamente, manteniendo limpios los logs de producción.
- Los colores autodetectan el soporte del terminal y respetan `NO_COLOR=1`.
- Encauzable: la salida de comandos puede enrutarse a través del logger para aplicar filtrado por nivel y tags.
- `B19_LOG_FORMAT=json` convierte cada línea en un objeto JSON que una canalización de logs lee sin parser; las líneas propias del servicio también se convierten en campos, y la línea original se conserva junto a ellos.

### Contenedor sin privilegios de root por defecto

- El contenedor se ejecuta como usuario sin privilegios de root (`ubuntu`, UID/GID 1000) con todos los archivos de runtime en propiedad de ese usuario.
- Una compilación en dos etapas separa la instalación del sistema a nivel root de la configuración del runtime a nivel de usuario.
- La identidad del usuario es configurable en tiempo de compilación, y un arranque opcional como root la reasigna al usuario del host para que los montajes bind conserven su propietario.

### Soporte de compilación y runtime aislados de internet (air-gapped/offline)

- Una única variable de entorno (`B19_OFFGRID_MODE=Y`) corta todo acceso a internet en tiempo de compilación y en runtime.
- En compilación: se bloquean las descargas, se saltan las actualizaciones de APT y se saltan los keyscans de SSH. Todos los artefactos deben provenir de los niveles de caché.
- En runtime: las comprobaciones de estado de red se saltan automáticamente con resultado saludable, así los contenedores permanecen en verde en redes aisladas.
- Las listas de paquetes APT pueden capturarse como snapshot e inyectarse para compilaciones de imagen totalmente offline.
- Los servicios de LAN (proxies de caché, registros) siguen siendo accesibles: offgrid bloquea internet, no toda la red.

### Inyección de overlays en runtime

- Se pueden inyectar archivos de configuración o datos al arrancar el contenedor estableciendo en `B19_OVERLAY` el nombre de un directorio.
- El contenido del overlay se copia recursivamente a la raíz del contenedor, sobrescribiendo los archivos existentes; no hace falta reconstruir la imagen.
- Se omite en modo inmutable, impidiendo la modificación en runtime de imágenes bloqueadas para producción.

### Imagen base reproducible (fijada por digest)

- La imagen base de Ubuntu está fijada por digest SHA-256, no por tag, lo que garantiza compilaciones deterministas.
- Admite varias series de Ubuntu (resolute, noble, jammy) seleccionables en tiempo de compilación.
- Los mirrors de APT son configurables por arquitectura para mirrors de LAN o entornos aislados.

### Validación de puertos

- Todas las variables de entorno `*PORT*` se validan al arrancar contra la lista de puertos prohibidos de WHATWG y contra los puertos privilegiados (\<1024).
- Detecta temprano configuraciones erróneas como `HTTP_PORT=22`, antes de que el servicio falle en silencio.
- Puede desactivarse en runtime sin reconstruir la imagen.

### Familia unificada de runners del ciclo de vida

- Ocho runners de hooks numerados cubren el ciclo de vida completo del contenedor: arranque, healthchecks, tests, bootstrap, hooks de compilación, benchmarks, reports y sesiones de shell.
- Todos los runners comparten el mismo patrón: deja caer un script numerado en un directorio y se autodescubre y ejecuta.
- Los scripts de distintas capas de imagen se mezclan: los hooks upstream y los derivados coexisten sin conflicto.
- Cada runner tiene semántica de fallo a medida: abortar ante error (entrypoint, bootstrap), continuar y contar fallos (healthchecks, tests), tener siempre éxito (reports).

### Autocarga de secretos de Docker (secrets)

- Los archivos de secretos de Docker se autodescubren y convierten en variables de entorno al arrancar.
- Los nombres de archivo en notación de puntos se mapean a variables de entorno en mayúsculas (`b19.npm.registry_host` se convierte en `B19_NPM_REGISTRY_HOST`).
- Los secretos requeridos pueden declararse por nombre; el contenedor se niega a arrancar si falta alguno.
- Las variables de entorno existentes tienen precedencia sobre los valores derivados de secretos.
- Los secretos también están disponibles en sesiones de shell interactivas y en healthchecks.
- Los secretos no UTF-8/binarios (claves, blobs DER, tarballs comprimidos con gzip) **no** se exportan como variables de entorno: Bash los trunca en el primer NUL y los bytes sueltos hacen fallar a cualquier herramienta que lea el entorno como UTF-8 (p. ej., `minijinja --env`, usado para plantillar configuraciones). Permanecen en disco en `/run/secrets/<name>` para lecturas basadas en archivo — que, de todos modos, es la única forma correcta de consumir un secreto binario.

### Hooks de shell interactivo (shell.d)

- Las sesiones `docker exec bash` cargan automáticamente los secretos de Docker y cualquier hook personalizado añadido por las imágenes derivadas.
- Los hooks se mezclan vía superposición de capas de Docker, así que la configuración de shell heredada y la específica del proyecto coexisten.

### Gestión elegante de señales

- El PID 1 es `catatonit -g`, que recoge los procesos zombi y reenvía señales a todo el grupo de procesos.
- Un conjunto configurable de señales Unix (TERM, INT, HUP, USR1, USR2, etc.) se captura y reenvía a cada proceso de servicio, que se detienen en orden inverso al de arranque.
- `docker stop` termina limpiamente el servicio sin procesos huérfanos ni pérdida de señales.

### Plantillas de configuración Jinja2 (minijinja-cli)

- Renderizado de plantillas compatible con Jinja2 tanto en tiempo de compilación como al arrancar el contenedor.
- Deja caer un archivo `.j2` en cualquier parte del directorio de la aplicación; se descubre en tiempo de compilación y se renderiza en cada arranque con todas las variables de entorno disponibles.
- El renderizado en runtime es paralelo y automático: las imágenes derivadas lo obtienen sin configuración alguna.
- Funciona con la raíz en solo lectura: las plantillas se renderizan en el tmpfs `/run/b19`, y si falta ese tmpfs el arranque se detiene en lugar de servir valores de compilación.

### Framework de tests integrado (test.d)

- Los tests se ejecutan dentro del contenedor en marcha vía `make test` o `docker exec`.
- Espera automáticamente a que pasen los healthchecks antes de ejecutar.
- Sin dependencia de ningún framework de tests: los tests son scripts de shell simples con códigos de salida, y una comprobación fallida indica qué esperaba y qué encontró.
- Admite plantillas Jinja2 en los tests, útil para afirmar en runtime valores fijados en compilación.
- Continúa ante fallos e informa del recuento total; nunca oculta resultados parciales.

### Nada se cuelga para siempre

- Cada paso de arranque, prueba y comando puntual tiene un límite de tiempo, así que una herramienta bloqueada falla de forma visible en lugar de detener un despliegue o una ejecución de CI.
- Las descargas estancadas se abortan, mientras que las lentas de cualquier tamaño se completan.
- Una llamada inestable puede reintentarse con espera progresiva con una sola opción, sin escribir un bucle a mano.
- Un reinicio opcional convierte un servicio atascado en estado no saludable en un contenedor que la política de reinicio recupera.

Consulta [use-timeouts](https://codeberg.org/b19/ubuntu/src/branch/main/docs/how-to/use-timeouts.md) para las opciones, los valores por defecto y cómo cambiarlos.

### Herramientas de utilidad preinstaladas

- `mold` como enlazador por defecto (con opción de desactivarlo).
- `fd` para búsqueda de archivos, `minijinja-cli` para renderizado de plantillas.
- `aria2c` para descargas multiconexión, `catatonit` como PID 1 para recoger zombis.
- Herramientas de compresión paralela: `pbzip2`, `pigz`, `pixz`.
- Herramientas gettext para la compilación de i18n, `cURL` para operaciones de red.

### Rutas XDG Base Directory

- Las rutas XDG estándar (`XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`) se establecen bajo el directorio home de la aplicación.
- Todas las rutas son escribibles por el usuario sin privilegios de root, sin escalada de privilegios.
<!-- textlint-enable -->
