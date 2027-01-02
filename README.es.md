# dbridge — Puente MCP Táctico para Oracle Database & SQL Studio

<p align="center">
  <img src="DBridgeIcon%20Exports/icon_512x512.png" alt="Logo de dbridge" width="128" height="128" />
</p>

<p align="center">
  <strong>Puente Model Context Protocol (MCP) seguro y de alto rendimiento junto a un estudio SQL táctico para bases de datos Oracle.</strong>
</p>

<p align="center">
  <a href="#características">Características</a> •
  <a href="#arquitectura">Arquitectura</a> •
  <a href="#herramientas-mcp">Herramientas MCP</a> •
  <a href="#configuración-con-asistentes-ia">Configuración IA</a> •
  <a href="#seguridad-y-bóvedas-nativas">Seguridad</a> •
  <a href="#instalación-y-compilación">Compilación</a> •
  <a href="#licencia">Licencia</a>
</p>

<p align="center">
  <strong>Idioma / Language:</strong>
  <a href="README.md">English</a> |
  <a href="README.es.md">Español</a>
</p>

---

## Visión General

**dbridge** (desarrollado por **Kyberix**) es una aplicación de escritorio y servidor CLI headless desarrollada con **Go**, **Wails v2**, **React 18**, **TypeScript** y **Tailwind CSS**. Concebida bajo el sistema de diseño **Kyberix AEGIS** (*Cyber-Minimalismo Táctico*), proporciona un puente de grado militar entre bases de datos Oracle (locales o remotas) y asistentes de programación con IA como Claude Desktop, Cursor, VS Code (GitHub Copilot), IntelliJ IDEA, Windsurf y Continue.

### ¿Por qué dbridge?

- **Cero dependencias de clientes Oracle externos**: Conectividad nativa pura en Go (`go-ora/v2`) — sin requerir CGO, sin descargar Oracle Instant Client y sin problemas de DLLs o dylibs.
- **Seguridad nativa para contraseñas**: Las credenciales jamás se almacenan en texto plano en disco; se resguardan de forma encriptada en los llaveros nativos del sistema operativo (**macOS Keychain** y **Windows Credential Manager**).
- **Firewall MCP endurecido**: Protege la integridad de la base de datos contra acciones destructivas de los agentes IA mediante modo Solo Lectura estricto, palabras clave bloqueadas configurables, control granular de PL/SQL y límites de filas por consulta.
- **Telemetría y Auditoría en Tiempo Real**: Inspección total de cada invocación de herramientas, medición de latencia, sentencias ejecutadas y clientes conectados.
- **Estudio SQL & PL/SQL Integrado**: Explorador de esquemas y ejecutor de consultas con soporte en vivo para la captura de salidas de `DBMS_OUTPUT.PUT_LINE`.
- **Experiencia Bilingüe Completa**: Localización nativa en Inglés y Español con detección automática del idioma del sistema y persistencia local.

---

## Características

### 1. Motor Oracle en Go Puro
- Conexión TCP y TCPS directa con versiones **Oracle 11g, 12c, 19c, 21c y 23ai**.
- Soporte para identificadores modernos `SERVICE_NAME` y tradicionales `SID`.
- **Importación Asistida (`tnsnames.ora` & DBeaver)**:
  - Detecta y analiza archivos `tnsnames.ora` (desde `$TNS_ADMIN`, `$ORACLE_HOME` o selector de archivos), autocompletando Host, Puerto, Service Name/SID y protocolo TCPS.
  - Importa perfiles de conexión Oracle existentes directamente desde tu workspace de **DBeaver** (`data-sources.json`).
- Encriptación SSL/TLS nativa y soporte para carpetas con **Oracle Wallet** (`cwallet.sso`) para conexiones seguras con Oracle Autonomous Cloud (ATP / ADW).
- Prueba interactiva de conexión con cálculo de latencia e identificación del banner de versión de la base de datos.

### 2. Firewall de Seguridad MCP Multicapa
- **Modo Solo Lectura Estricto (SELECT Only)**: Bloquea automáticamente sentencias DDL y DML destructivas (`INSERT`, `UPDATE`, `DELETE`, `DROP`, `ALTER`, `TRUNCATE`, `CREATE`, `MERGE`, etc.).
- **Lexer con Eliminación de Comentarios**: Limpia comentarios (`--` y `/* ... */`) y cadenas literales antes de evaluar las reglas, evitando técnicas de evasión de seguridad.
- **Lista Dinámica de Palabras Clave Bloqueadas**: Personalizable directamente desde la interfaz.
- **Control de Ejecución PL/SQL**: Habilita o deshabilita la capacidad de los agentes IA para correr bloques anónimos PL/SQL (`oracle_execute_plsql`).
- **Límite de Ventana de Filas**: Techo máximo de registros por consulta para no saturar la ventana de contexto de los modelos LLM.
- **Simulador de Políticas en Vivo**: Permite probar cómo reacciona el firewall ante cualquier sentencia SQL arbitraria en tiempo real.

### 3. Transportes MCP Endurecidos
- **STDIO (recomendado)**: `dbridge --mcp` — lo lanza el IDE, sin superficie de red.
- **HTTP local** (puerto `8085` por defecto, enlazado solo a `127.0.0.1`):
  - `POST /mcp`: endpoint Streamable-HTTP petición/respuesta (202 para notificaciones).
  - `GET /sse` + `POST /message?sessionId=...`: transporte SSE heredado.
  - Todos los endpoints exigen `Authorization: Bearer <token>` (token en el llavero del SO, rotable desde la UI). Se rechazan cabeceras `Host` no locales y `Origin` ajenos (protección DNS-rebinding / sitios web); cuerpos limitados a 4 MiB; IDs de sesión SSE aleatorios.
- Negociación de protocolo: `2025-06-18`, `2025-03-26`, `2024-11-05`.

### 4. Descubrimiento en IDEs y Agentes (1 clic)
El diálogo **MCP** detecta los clientes instalados y registra dbridge (entrada `dbridge`; las entradas antiguas `dbridge-oracle` se migran):

| Cliente | Archivo |
| :--- | :--- |
| VS Code / Insiders · GitHub Copilot | `mcp.json` de usuario (`servers`) o `.vscode/mcp.json` del workspace |
| IntelliJ / JetBrains · GitHub Copilot | `~/.config/github-copilot/intellij/mcp.json` (Windows: `%LOCALAPPDATA%\github-copilot\intellij\mcp.json`) |
| IntelliJ / JetBrains · Junie | `~/.junie/mcp/mcp.json` |
| OpenAI Codex (CLI + extensiones IDE) | `~/.codex/config.toml` (`[mcp_servers.dbridge]`, respeta `CODEX_HOME`) |
| GitHub Copilot CLI | `~/.copilot/mcp-config.json` |
| Claude Desktop, Cursor, Windsurf | sus archivos `mcpServers` |

Los archivos se fusionan (otros servidores intactos), se escriben de forma atómica y el original se conserva una vez como `*.dbridge.bak`. Las configuraciones HTTP con token se escriben con modo `0600`; los archivos de workspace nunca contienen el token (VS Code lo solicita con `${input:dbridge-token}`). JetBrains AI Assistant se configura en su UI con el JSON del diálogo.

### 5. Auditoría persistente con detección de manipulaciones
- **Actividad → Sesiones MCP** registra intercambios JSON-RPC por stdio, HTTP y SSE, con método, herramienta, cliente declarado, proyecto, destino, resultado y duración. Stdio y SSE tienen identificadores locales de correlación; las llamadas HTTP sin estado no se agrupan por dirección.
- Expande un intercambio para consultar la solicitud y respuesta saneadas. Se omiten credenciales, filas SQL, salidas SSH y texto privado de memoria en lugar de guardarlos literalmente.
- La aplicación y stdio comparten una base SQLite local privada en el directorio de configuración. **Ajustes → Retención de trazas MCP** usa 30 días por defecto. La limpieza solo afecta al nuevo almacén. **Verificar integridad** comprueba la cadena de hashes conservada; no es un registro firmado ni anclado externamente.
- **Auditoría anterior** conserva la actividad del operador y los JSONL históricos. Limpiar la vista no borra los archivos originales.

### 6. Estudio de Consultas SQL & PL/SQL
- Árbol interactivo de objetos del esquema (Tablas, Vistas, Procedimientos y Paquetes).
- Detalle de columnas, tipos de datos de Oracle, nulabilidad e indicadores de clave primaria (PK).
- Grilla de resultados con telemetría de ejecución y exportación a CSV.
- Consola CRT de ejecución PL/SQL con captura en vivo de `DBMS_OUTPUT.PUT_LINE`.

---

### 7. Proyectos y Contextos
- Un **proyecto** agrupa varios repositorios (carpetas raíz) con las conexiones de base de datos y hosts SSH que le pertenecen, una conexión por defecto opcional, sus reglas de hardening y su propia capa de memoria. Una carpeta solo puede pertenecer a un proyecto.
- El **contexto global** siempre existe. Las conexiones y hosts SSH marcados como **Global** son visibles desde cualquier contexto; los demás solo dentro de los proyectos que los vinculan. Los recursos creados antes de los proyectos se migran como globales, así que nada de lo que un agente ya veía desaparece.
- dbridge resuelve el contexto del agente desde `project_path` (o el directorio de trabajo en stdio): repositorio → el proyecto que lo contiene → global. El agente ve los recursos globales más los vinculados a ese proyecto; `oracle_switch_connection` cambia la base de datos solo para ese contexto y esa sesión del servidor.
- Página **PROYECTOS**: repositorios, recursos vinculados, base de datos por defecto, memoria y reglas del proyecto, y configuración del agente en un clic para la carpeta del proyecto. Un selector de contexto en la parte superior de la barra lateral acota el resto de la aplicación.

### 8. Memoria en Capas (inspirada en Engram)
- La memoria se organiza en capas que se heredan: **repo** (`<repo>/.dbridge/memory.db`), **proyecto** (`~/.oramcp/memory/projects/<id>.db`) y **global** (`~/.oramcp/memory/global.db`). `mem_search` y `mem_context` agregan todas las capas del contexto del agente, de la más cercana a la más lejana; un `topic_key` en una capa cercana oculta la misma clave en capas lejanas. SQLite en Go puro, sin CGO. Un `.dbridge/.gitignore` mantiene la base del repositorio fuera de Git.
- Por defecto los agentes escriben en la capa del repositorio y pueden escribir en la del proyecto. Lo que escriben en la capa **global** se guarda como **propuesta** que el operador aprueba o rechaza en la aplicación; los agentes no pueden modificar ni eliminar memorias globales. El operador puede promover una memoria una capa hacia arriba (repo → proyecto → global).
- El proyecto se resuelve desde `project_path` (o el directorio de trabajo del proceso stdio): la carpeta más cercana que contenga `.dbridge/` o `.git`. Se rechazan el directorio home y las raíces del sistema de archivos.
- Memorias curadas por el agente (`decision`, `architecture`, `bugfix`, `pattern`, `config`, `discovery`, `learning`) con búsqueda FTS5 insensible a acentos, upsert por `topic_key` con historial de versiones, deduplicación de duplicados exactos, redacción de `<private>...</private>`, candidatos de conflicto que juzga el agente, sesiones con resumen atómico y un contexto acotado en tamaño (16 KiB por defecto).
- Página **MEMORIA**: vista heredada con etiqueta de capa, exploración y edición por capa, bandeja de propuestas, promoción, sesiones y juicio de relaciones.

### 9. Repositorio de Reglas de Hardening
- Almacén central de reglas en `~/.oramcp/hardening.db`, gestionado **solo** desde la aplicación. Los agentes pueden leer las reglas pero nunca modificarlas.
- Tres alcances: **global** (todos los proyectos), **workspace** (un grupo con nombre de carpetas raíz; aplica a cualquier repositorio bajo una de ellas) y **ruta** (un repositorio o carpeta y todo lo que contiene).
- Severidad (`must`, `should`, `info`), prioridad, categoría, etiquetas y activación. Una regla más específica reemplaza a las genéricas que comparten su `key` (p. ej. una regla `tests` del repositorio sustituye a la regla global `tests`).
- Los workspaces son los proyectos descritos arriba. Página **REGLAS**: gestión de reglas globales y por ruta, vista previa de reglas efectivas para cualquier carpeta, exportación/importación JSON (fusionar o reemplazar).

### 10. Harness de agentes (contrato obligatorio para agentes del IDE)
- Desde la pestaña **Conectar agente** de un proyecto, **Instalar** escribe el contrato de DBridge en los ficheros de instrucciones que GitHub Copilot (VS Code e IntelliJ) carga por sí mismo: el protocolo obligatorio de inicio de sesión (`hardening_get_rules`, `mem_context`), la metodología, una exención explícita para tareas ajenas al código y una copia de las reglas MUST.
- Dos niveles, para que las reglas se inyecten tanto si abres una carpeta maestra con varios repositorios como un solo repositorio: cada raíz del proyecto recibe el contrato de workspace más ficheros `.github/instructions/dbridge-repo-*.instructions.md` (`applyTo` cada repositorio, solo con las reglas que ese repositorio añade), y cada repositorio bajo una raíz recibe su propio contrato.
- Ficheros: `.github/copilot-instructions.md` (por defecto), `AGENTS.md` (opcional). El contenido va entre los marcadores `<!-- dbridge:harness:begin … -->` / `<!-- dbridge:harness:end -->`; tu propio texto nunca se toca. Cada fichero muestra *al día*, *desactualizado*, *falta* o *editado a mano*; sincronizar conserva los bloques editados salvo que lo fuerces, y desinstalar elimina solo el contenido de DBridge.
- La sincronización automática reescribe los ficheros cuando cambian las reglas, el proyecto o los ajustes del harness. *Mantener fuera de git* añade los ficheros escritos a `.git/info/exclude`. Untagged entries, including legacy DBridge exclusions, are left in place; review and remove any obsolete legacy patterns manually.
- **Agentes por rol** (opcional): `.github/agents/dbridge-{orchestrator,explorer,implementer,verifier,reviewer}.agent.md` en ambos niveles. El orquestador delega solo con un motivo; explorador y revisor son de solo lectura. Cada rol tiene su lista ordenada de modelos (el nombre que muestra el selector de modelos de Copilot; vacío usa el modelo del chat) y su nivel de razonamiento, para que modelos baratos lean y modelos capaces decidan.
  DBridge protects the entire generated agent, including its YAML header. It never replaces an unmanaged file at the same path. If an older agent's header cannot be verified, review the file before using Force Sync or removing it manually.
- **Hook de VS Code** (opcional, desactivado por defecto): `.github/hooks/dbridge-advisory.json` en ambos niveles, un hook del harness Copilot de VS Code (no el harness Local obsoleto) que ejecuta `dbridge hook` al inicio de sesión. `dbridge hook` es asesor: solo devuelve `additionalContext` recordando el contrato y las llamadas de inicio de sesión, nunca una decisión de permisos, y DBridge nunca cambia ajustes del IDE.
- **Cumplimiento al inicio de sesión**: Actividad y la pestaña Conectar agente del proyecto muestran, por sesión MCP registrada, si `hardening_get_rules` y `mem_context` se completaron con éxito antes de la primera llamada a otra herramienta MCP (*observado*, *no observado* o *evidencia insuficiente* cuando el inicio de sesión falta en los registros conservados). Se deriva solo de los registros MCP de DBridge y no observa otras acciones del IDE.
- Rule export files may include an optional `check`: `{"kind":"forbidden_path","glob":"**/generated/*.go"}`, `{"kind":"forbidden_diff","regex":"DEBUG"}`, or `{"kind":"command","argv":["formatter","--check"]}`. An omitted or null check is prompt-only. These are check definitions; importing a command never grants permission to execute it.
- `dbridge check [--staged] [--path <dir>]` checks effective rules against tracked changes. The default compares the working tree with HEAD; `--staged` checks the index, including the first commit. Path globs match changed destinations, not deletions. Regex checks inspect added text, not binary paths or unchanged renames. Exit codes: `0` no MUST violations, `1` MUST violation, `2` incomplete check. SHOULD violations are advisory.
- Use `dbridge check --path <dir> --approve-command <rule-id>` from an interactive terminal to approve the exact command for that repository and rule version; `--revoke-command <rule-id>` removes approval. Command checks invoke an executable directly rather than through a shell. Unapproved or timed-out commands fail with exit `2`. Staged commands run in a temporary tree of regular files materialized from the index (no symlinks, submodules, untracked dependencies or Git metadata); other approved commands run in the worktree. Approve only trusted commands: this is not an OS sandbox.
- In Projects → Connect agent → Git pre-commit, install or remove the optional hook for each repository separately. It runs `dbridge check --staged` and stops the commit when the check returns nonzero. Existing and edited hooks, custom `core.hooksPath`, and shared worktree hooks are left alone. To integrate manually, add `dbridge check --staged || exit $?` to a shell hook after ensuring `dbridge` is on its PATH.
- MCP: las instrucciones del servidor declaran el contrato obligatorio, y el prompt `dbridge_start` devuelve el protocolo con las reglas de una ruta.

## Herramientas MCP

dbridge expone las siguientes herramientas del Model Context Protocol a los modelos IA conectados:

| Nombre de Herramienta | Descripción | Parámetros |
| :--- | :--- | :--- |
| `oracle_query` | Ejecuta una consulta SQL sanitizada sujeta al filtro de seguridad. | `query` (cadena, obligatoria), `max_rows` (número, opcional) |
| `oracle_execute_plsql` | Ejecuta un bloque anónimo PL/SQL y captura la salida `DBMS_OUTPUT`. | `block` (cadena, obligatoria) |
| `oracle_list_tables` | Lista todas las tablas, vistas y paquetes del esquema activo. | *ninguno* |
| `oracle_describe_table`| Obtiene metadatos de una tabla: columnas, tipos, nulabilidad y PKs. | `table_name` (cadena, obligatoria) |
| `oracle_list_connections` | Lista las conexiones visibles en el contexto del agente y la que está en uso: `{context, connections}`. | *ninguno* |
| `oracle_switch_connection` | Cambia la base de datos usada en el contexto del agente durante esta sesión del servidor (solo entre conexiones visibles). | `connection_id` (cadena, obligatoria) |
| `ssh_list_hosts` | Lista los hosts SSH expuestos a MCP y su política (sin credenciales). | *ninguno* |
| `ssh_exec` | Ejecuta un comando no interactivo en un host habilitado; devuelve código de salida, stdout y stderr. | `command` (string, requerido), `host` (opcional si hay un único host) |
| `ssh_read_file` | Lee el inicio de un archivo de texto remoto. | `path` (string, requerido), `max_bytes`, `host` |
| `ssh_list_dir` / `ssh_stat` | Lista un directorio remoto / devuelve metadatos vía SFTP. | `path` (requerido), `max_entries`, `host` |
| `ssh_write_file` | Escribe texto (≤1 MiB) en un archivo remoto de forma atómica. | `path`, `content` (requeridos), `overwrite`, `host` |
| `ssh_mkdir` / `ssh_rename` / `ssh_delete` | Crea directorios, mueve rutas, elimina archivos o directorios vacíos (recursivo solo en modo `full`). | `path` / `from`, `to`; `parents`, `overwrite`, `recursive`, `host` |
| `ssh_download` / `ssh_upload` | Transfiere un archivo entre el host remoto y el proyecto local del agente (nunca fuera de él, nunca archivos de credenciales). | `remote_path`, `local_path` (requeridos), `overwrite`, `project_path`, `host` |

El servidor marca `oracle_list_tables`, `oracle_describe_table` y `oracle_list_connections` como herramientas de solo lectura e idempotentes. SQL y PL/SQL se anuncian conservadoramente como operaciones que pueden tener efectos destructivos y acceder a sistemas externos. El cambio de conexión se anuncia como una modificación idempotente del estado local. Estas anotaciones informan al cliente; no conceden permisos ni eliminan sus confirmaciones.

Los recursos MCP anunciados para las tablas del esquema activo se pueden abrir con `resources/read`. Devuelven nombres de columnas, tipos, nulabilidad y claves primarias en JSON, sin filas de datos. El servidor también indica al agente que utilice las herramientas MCP para Oracle. Las advertencias de VS Code por scripts Python o comandos de terminal pertenecen al agente y a la configuración de aprobaciones de VS Code; dbridge no puede suprimirlas.

Todas las herramientas `oracle_*` y `ssh_*` aceptan además un `project_path` opcional que selecciona el contexto (recursos globales + del proyecto). Una conexión o host fuera del contexto se informa como no encontrado. El recurso `dbridge://capabilities` describe las herramientas, la política Oracle y los hosts SSH habilitados.

## Puente SSH

Agrega máquinas en la pestaña **SSH**. Un agente puede operar sobre ellas vía MCP **sin conocer nunca las credenciales**: dbridge se autentica en su nombre.

**Credenciales.** Contraseña o clave privada — OpenSSH, PEM (PKCS#1/#8/SEC1) y **PuTTY `.ppk` v2/v3** (RSA, Ed25519, ECDSA; claves cifradas con Argon2id/Argon2i o KDF SHA-1 de v2, MAC verificado). El backend lee el archivo de clave (no pasa por la UI) y lo guarda, fragmentado, en el llavero del SO junto con la frase de paso; puedes borrar el archivo original. Nada secreto se escribe en `config.json`.

**Fijación de clave de host.** *Probar* conecta y aborta el handshake **antes de enviar credenciales** si la clave no está fijada, mostrando su huella SHA256 (y si coincide con `~/.ssh/known_hosts`). La confirmas una vez; después cualquier otra clave se rechaza como posible MITM. Cambiar host/puerto revoca la confianza y el acceso MCP.

**Exposición explícita.** Un host está oculto para MCP hasta que lo habilitas (requiere clave fijada y credenciales guardadas). Deshabilitarlo surte efecto en la siguiente llamada, también en procesos STDIO de IDEs ya abiertos (la configuración se recarga al cambiar).

**Política por host** (aplicada en el servidor, nunca por el modelo):

| Modo | Qué puede ejecutar el agente |
| :--- | :--- |
| `read_only` (por defecto) | Comandos de inspección curados (`ls`, `cat`, `df`, `ps`, `systemctl status`, `journalctl`, `docker ps/logs`, `kubectl get` …) con flags peligrosos bloqueados (`tail -f`, `find -exec/-delete`, `sort -o`, `journalctl --vacuum` …). Sin pipes, redirecciones, `$()`, backticks ni saltos de línea. Rutas de credenciales (`.ssh/`, `shadow`, `*.pem`, `.env`, `.aws/` …) rechazadas. |
| `allowlist` | Solo los prefijos de comando que listes (p. ej. `systemctl restart myapp`). Sin sintaxis de shell. |
| `full` | Cualquier comando, incluidos pipes y escrituras. |

Los patrones denegados (regex; por defecto bloquean `rm -rf /`, `mkfs`, `dd of=/dev/…`, shutdown/reboot, fork bombs, `curl | sh` …) aplican en todos los modos; un patrón inválido falla cerrado. Cada host tiene además tiempo límite (el proceso remoto se mata), tope de salida por flujo y límite de comandos por minuto.

**Endurecimiento y resiliencia de sesión.** Sin PTY, sin stdin, sin variables de entorno, sin reenvío de agente ni de puertos; keyboard-interactive solo responde a un único prompt de contraseña oculto. Las conexiones se agrupan por host con keepalives, desalojo por inactividad, límite de sesiones concurrentes y una sola reconexión cuando una conexión obsoleta no puede abrir sesión (nunca se reintenta un comando que pudo haber empezado).

**Gestor de archivos (SFTP).** Los archivos se gestionan vía SFTP sobre la misma conexión fijada y reutilizada. La política de cada host añade permisos de archivos, todos **desactivados por defecto** salvo la lectura: `allowFileRead` (listar, metadatos, leer, descargar), `allowFileWrite` (escribir, crear directorios, renombrar, eliminar, subir), `allowFileTransfer` (descargar/subir entre el host y el proyecto local del agente, que debe estar dentro de la carpeta donde arrancó el servidor MCP o dentro de la raíz de un workspace de Hardening, nunca una carpeta que el agente solo nombra; se rechazan `.git/` y los archivos de credenciales), `remoteRoots` (limita toda ruta remota a esos directorios; se comprueba sobre la ruta canónica tras resolver symlinks, así que `..` y los symlinks no permiten escapar), `maxTransferMb` (50 por defecto) y `transferTimeoutSeconds` (300 por defecto). Las rutas de credenciales se rechazan salvo en modo `full`. Escrituras y subidas usan un nombre temporal y se renombran al final; nada se sobrescribe salvo que se pida. La aplicación de escritorio ofrece las mismas operaciones al operador (sin la política del agente, pero auditadas como `sftp_*`). No se usa SCP puro: SFTP permite listar, consultar metadatos, renombrar y eliminar, y es el protocolo por defecto de WinSCP.

Usa una cuenta dedicada de mínimo privilegio en cada host: la política limita lo que dbridge reenvía; los permisos del SO remoto son la frontera final.

### STDIO directo e inspección en Copilot

El mismo binario abre la interfaz sin argumentos y ejecuta MCP con `--mcp` o `stdio`. No requiere Python ni un shell intermediario. La instalación de VS Code genera `type: "stdio"` y la ruta absoluta del ejecutable. La opción **Inspección** de la interfaz añade `--inspect`.

Ejemplo de `.vscode/mcp.json` (sustituir la ruta y el ID por valores reales):

```json
{
  "servers": {
    "dbridge": {
      "type": "stdio",
      "command": "/ruta/absoluta/dbridge",
      "args": ["--mcp", "--inspect", "--connection", "ID_DEL_PERFIL", "--timeout", "30s"]
    }
  }
}
```

En Windows, usar la ruta absoluta a `dbridge.exe`. `--connection` acepta un ID de perfil existente y requiere `--inspect`. Si se omite, inspección fija el perfil activo al iniciar el proceso; para elegir otro hay que reiniciar el servidor. No modifica la conexión guardada. La lista de herramientas queda limitada a `oracle_list_tables`, `oracle_describe_table` y `oracle_query`; las llamadas directas a las herramientas ocultas también se rechazan.

Inspección fuerza la política de lectura, deshabilita PL/SQL y rechaza enlaces de base de datos y llamadas directas a rutinas fuera de una lista conservadora de funciones SQL integradas. Por ejemplo, admite `COUNT`, `NVL` y `UPPER`, pero bloquea `UTL_HTTP.REQUEST`, funciones propias y funciones calificadas por esquema. Algunas expresiones válidas, como CTE con una lista explícita de columnas, requieren simplificar el SQL en este modo.

Las consultas MCP bajo inspección o política `read_only` usan `SET TRANSACTION READ ONLY` en una transacción que siempre se revierte. Si Oracle no permite establecer ese modo, la consulta no se ejecuta. Utilizar además un usuario Oracle con `CREATE SESSION` y únicamente las concesiones de lectura necesarias, sin permisos DML/DDL ni ejecución de rutinas de escritura o red. Revisar vistas y sinónimos: una rutina autónoma invocada indirectamente puede superar las restricciones de la transacción. Por esa razón `oracle_query` conserva `readOnlyHint: false`, incluso en inspección.

Los argumentos se validan también en el servidor. `max_rows` debe ser un entero positivo que no exceda la política; el valor por defecto es el menor entre 100 y el límite. Una política sin límite positivo utiliza 500. Se rechazan scripts SQL con varias sentencias, literales/comentarios incompletos, secuencias `NEXTVAL`, bloqueos `FOR UPDATE` y funciones PL/SQL en CTE bajo política de lectura. Los modos `custom` y `full` conservan sus permisos para una sola sentencia SQL.

Cada operación MCP tiene un plazo predeterminado de 30 segundos; `--timeout` permite valores positivos hasta `10m`. STDIO acepta `notifications/cancelled`, sigue leyendo durante una consulta y omite la respuesta de una solicitud cancelada explícitamente. La cancelación se propaga al driver; no revierte cambios ya confirmados por operaciones permitidas en otros modos. La cola admite hasta 32 solicitudes pendientes y cada mensaje de entrada tiene un máximo de 10 MiB. Los diagnósticos van a stderr, stdout contiene exclusivamente JSON-RPC y los errores de lectura/escritura terminan el transporte.

Después de actualizar el ejecutable, reiniciar el servidor desde **MCP: List Servers** y ejecutar **MCP: Reset Cached Tools**. Comprobar que Copilot usa las herramientas MCP, no la terminal para lanzar Python. Las decisiones de confianza y aprobación siguen perteneciendo a VS Code. Opcionalmente, macOS y Linux permiten `sandboxEnabled`; configurar el acceso a `.oramcp`, wallets, credenciales del sistema y los hosts Oracle, y validar la conexión antes de activarlo. Ver la [configuración MCP oficial de VS Code](https://code.visualstudio.com/docs/agents/reference/mcp-configuration).

### Navegación de código local por STDIO

Agregue `--code-root` y la ruta absoluta de la raíz Git a los argumentos del
cliente STDIO: `dbridge --mcp --code-root /ruta/absoluta/al/repositorio`.
DBridge usa Git local para validar la raíz al iniciar. Habilita seis herramientas:

- `code_explore`: recibe en `query` nombres de símbolos o palabras y devuelve
  hasta 8 declaraciones con su código, quién las llama, qué llaman y las rutas
  de llamadas entre ellas.
- `code_symbols`: declaraciones; `source: true` agrega su código actual.
- `code_references`: referencias sintácticas.
- `code_calls`: llamadas salientes de una rutina.
- `code_callers`: quién llama a un nombre, con la declaración que lo hace.
- `code_impact`: usos transitivos de una declaración, `depth` 1–5 (3 por defecto).

Las cinco últimas reciben un `name` exacto; todas menos `code_explore` aceptan
`limit` (1–100; 25 por defecto).

El cliente no puede cambiar el repositorio. Cada consulta comprueba los archivos
actuales y reutiliza el análisis en memoria de los que no cambiaron. Devuelve rutas
relativas y posiciones. Solo `code_explore`, y `code_symbols` con `source`,
devuelven código, hasta 16 KB por declaración y 64 KB por respuesta, y solo de
archivos que siguen iguales a lo indexado. `code_impact` sigue únicamente las
llamadas demostradas y lista aparte las no demostradas con el mismo nombre; un
resultado vacío no prueba que un cambio sea seguro. Una coincidencia incluye `target`, con
la declaración y su posición relativa al repositorio, solo cuando el código
fuente demuestra un destino único.
Las herramientas no están habilitadas por defecto, en el HTTP de escritorio
ni con `--inspect`. Consulte los [lenguajes compatibles](backend/codeintel/README.md).
El índice omite enlaces simbólicos, rutas ocultas, `vendor`, `node_modules` y los
archivos sin seguimiento que Git ignora, como los generados al compilar.

### Herramientas de Memoria de Proyecto y Hardening

Las herramientas de memoria y hardening aceptan un `project_path` opcional (ruta absoluta del repositorio). Es **obligatorio sobre HTTP/SSE**, donde el servidor no conoce el directorio de trabajo del agente; en stdio toma el directorio de trabajo del proceso. La respuesta de `initialize` incluye instrucciones para que los agentes llamen a `hardening_get_rules` y `mem_context` al iniciar sesión.

| Herramienta | Descripción | Parámetros |
| :--- | :--- | :--- |
| `hardening_get_rules` | Reglas base efectivas (global + workspace + carpeta) del proyecto. Solo lectura. | `format` (`markdown`\|`json`, opcional) |
| `mem_current_project` | Devuelve la cadena de contexto resuelta: `{path, repo, project, levels, stats}`. | *ninguno* |
| `mem_save` | Guarda una memoria curada en una capa (`repo` por defecto, `project`, o `global` como propuesta); `topic_key` actualiza y conserva historial; devuelve candidatos de conflicto. El antiguo `scope: personal` equivale a `global`. | `title`, `type`, `content` (obligatorios), `layer`, `topic_key`, `scope`, `session_id` |
| `mem_search` | Búsqueda de texto completo insensible a acentos en todas las capas; cada resultado incluye `layer`. Sin repositorio solo busca en la memoria global. | `query` (obligatorio), `type`, `scope`, `limit` |
| `mem_get` | Memoria completa con relaciones e historial de versiones opcional. | `id` (obligatorio), `layer`, `include_history` |
| `mem_context` | Resumen acotado con una sección por capa (repo, proyecto, global). | `max_bytes`, `compact` |
| `mem_update` | Actualiza una memoria, versionando cambios de título/contenido. Rechazado en la capa global. | `id` (obligatorio), `layer`, `title`, `content`, `type`, `topic_key` |
| `mem_delete` | Eliminación lógica (restaurable desde la aplicación). Rechazado en la capa global. | `id` (obligatorio), `layer` |
| `mem_session_start` / `mem_session_end` | Ciclo de vida de sesión; al cerrar guarda el resumen de forma atómica. | `session_id`, `summary` |
| `mem_judge` | Registra el veredicto sobre una relación pendiente. Rechazado en la capa global. | `relation_id`, `relation` (obligatorios), `layer`, `reasoning`, `confidence` |
| `mem_save_prompt` | Guarda la petición del usuario que motivó el trabajo. | `content` (obligatorio), `session_id` |

---

## Explorador de código de escritorio

**Código**, en la barra lateral, explora un repositorio Git local dentro de la
aplicación. Es independiente del servidor MCP: no necesita `--code-root` ni da
acceso alguno a los agentes.

1. Elige la raíz del repositorio con el selector de carpetas. Es la única forma
   de fijarla o cambiarla.
2. Revisa su estado: último refresco correcto, duración, recuentos y archivos
   omitidos. Si un refresco falla, se conserva el último índice válido y se marca
   como desactualizado.
3. Busca por símbolo o palabra, o recorre las carpetas y abre las declaraciones
   de un archivo.
4. Abre una declaración para ver sus referencias, quién la llama, a qué llama y
   su impacto transitivo (hasta tres niveles), y síguelos.

Las relaciones confirmadas aparecen separadas de los usos con el mismo nombre sin
destino demostrado. Un impacto vacío no demuestra que un cambio sea seguro. Si un
archivo cambia después de seleccionar una de sus declaraciones, vuelve a buscar:
el explorador no adivina a cuál te referías. No ejecuta, escribe ni envía nada, y
el índice vive solo en memoria.

## Configuración con Asistentes IA

Abre dbridge → **MCP :8085** en la barra superior → **Descubrimiento en IDEs y agentes**, elige el transporte (STDIO recomendado) y pulsa **Configurar** junto a cada cliente detectado. Reinicia/recarga el cliente (VS Code: *MCP: List Servers → Restart*); descubrirá todas las herramientas Oracle y SSH vía `tools/list`.

Entrada STDIO manual (VS Code / Copilot JetBrains usan `servers`; Claude, Cursor, Windsurf y Junie usan `mcpServers`):

```json
{ "servers": { "dbridge": { "type": "stdio", "command": "/ruta/absoluta/dbridge", "args": ["--mcp"] } } }
```

Codex (`~/.codex/config.toml`):

```toml
[mcp_servers.dbridge]
command = "/ruta/absoluta/dbridge"
args = ["--mcp"]
startup_timeout_sec = 20
tool_timeout_sec = 120
```

HTTP (requiere la app abierta; token desde el diálogo MCP):

```json
{
  "inputs": [{ "type": "promptString", "id": "dbridge-token", "description": "DBridge MCP bearer token", "password": true }],
  "servers": { "dbridge": { "type": "http", "url": "http://127.0.0.1:8085/mcp", "headers": { "Authorization": "Bearer ${input:dbridge-token}" } } }
}
```

> **Cambio incompatible:** el servidor HTTP/SSE ahora escucha solo en `127.0.0.1` y exige el token bearer. Vuelve a pulsar *Configurar* en los clientes que usaban `http://localhost:8085/sse`.

---

## Seguridad y Bóvedas Nativas

Contraseñas, claves SSH, frases de paso y el token HTTP nunca se escriben en texto plano en archivos de configuración; viven en el almacén de credenciales del SO vía `go-keyring`:

- **macOS**: Llavero. **Windows**: Administrador de credenciales (las claves SSH grandes se fragmentan bajo su límite de 2,5 KB por elemento). **Linux**: Secret Service (GNOME Keyring / KWallet).

Los metadatos se guardan en `~/.oramcp/config.json` (`0600`) con escritura atómica; una configuración ilegible se aparta como `config.json.corrupt-<ts>` en lugar de sobrescribirse.

---

## Arquitectura

```
dbridge/
├── app.go                 # Puente Wails IPC y controladores de eventos
├── main.go                # Punto de entrada y procesador de flags CLI
├── backend/
│   ├── audit/             # Telemetría y buffer en memoria de auditoría
│   ├── config/            # Perfiles de conexión y persistencia
│   ├── db/                # Motor Oracle en Go puro (go-ora/v2) y PL/SQL runner
│   ├── mcp/               # Servidor Model Context Protocol (SSE y Stdio)
│   ├── security/          # Firewall SQL, tokenizador y bóveda del SO
│   └── tests/             # Suites de pruebas de seguridad y lógica
├── frontend/
│   ├── src/
│   │   ├── components/    # Vistas y modales brutalistas (Conexiones, Studio, etc.)
│   │   ├── i18n/          # Motor de internacionalización (Inglés / Español)
│   │   ├── App.tsx        # Contenedor raíz de la aplicación
│   │   └── main.tsx       # Montaje de React 18
└── build/                 # Recursos de empaquetado Wails, iconos y binarios
```

---

## Instalación y Compilación

### Requisitos Previos

- **Go**: 1.22 o superior
- **Node.js**: 18+ y npm
- **Wails CLI v2**:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```

### Modo de Desarrollo

Ejecuta el entorno con recarga en caliente para Go y React:

```bash
# Clonar el repositorio
git clone https://github.com/Kyberix/dbridge.git
cd dbridge

# Iniciar servidor de desarrollo con live reload
wails dev
```

Para desarrollo o pruebas sin la bóveda del sistema (por ejemplo con un `HOME` aislado, donde macOS indica "keychain not found"), arranca con `DBRIDGE_SECRET_STORE=memory wails dev`. Los secretos quedan solo en la memoria del proceso y se pierden al salir; no lo uses para credenciales reales que debas conservar.

### Compilación para Producción

Genera los binarios empaquetados e instaladores:

```bash
# Compilar para el sistema operativo actual (macOS o Windows)
wails build -clean -tags gotreesitter_no_copyleft

# Ubicación del ejecutable generado:
# macOS:   build/bin/dbridge.app
# Windows: build/bin/dbridge.exe
```

### Ejecutar Pruebas Unitarias

```bash
go test -v ./backend/...
```

### Suite End-to-End

`e2e_test.go` (build tag `e2e`) ejecuta la `App` real contra una base Oracle Free 23ai y un servidor OpenSSH desechables, definidos en `e2e/docker-compose.yml` (Docker u OrbStack). Usa un `HOME` aislado y un llavero en memoria, así que nunca toca tu configuración ni el llavero del sistema. El tráfico de agentes pasa por el transporte MCP HTTP con su token. Cubre: autenticación HTTP, los bindings de Oracle del escritorio (consultas, PL/SQL con `DBMS_OUTPUT`, exploración del esquema, errores), la política de solo lectura para agentes (DML bloqueado, varias sentencias, `max_rows` inválido, PL/SQL deshabilitado), visibilidad y cambio de conexión, el almacén de trazas MCP y su cadena de hashes, el anclaje de la clave de host SSH, el gestor de archivos del operador, la política de comandos y archivos SSH para agentes, la revocación del acceso y la memoria de proyecto con redacción de `<private>`.

```bash
docker compose -f e2e/docker-compose.yml up -d   # la primera vez descarga ~1,5 GB
go test -tags e2e -run TestE2E -v -count=1 .
docker compose -f e2e/docker-compose.yml down -v
```

### Verificaciones de Tokens del Frontend

La UI está preparada para skins: todo color debe provenir de un token declarado en `frontend/src/style.css`. Dos verificaciones lo garantizan:

```bash
cd frontend

# Sin literales de color ni clases de paleta fuera de la capa de tokens, y sin imports directos de la librería de iconos
npm run check:leaks

# Cada clase de utilidad de color resuelve a un token declarado
npm run check:tokens
```

### Skins

Un skin cambia color, iconografía y fuentes manteniendo idénticas todas las funcionalidades y el layout. Cada skin vive en `frontend/src/skins/<nombre>/`:

- `tokens.css` — sobrescribe los tokens de diseño declarados en `frontend/src/style.css` (valores de `:root`), incluida la geometría (`--radius-button`, `--radius-input`, `--radius-card`) y las fuentes (`--font-ui`, `--font-code`). Si incluye archivos de fuentes, declara ahí sus reglas `@font-face`.
- `icons.ts` — exporta los mismos nombres de icono que `frontend/src/skins/default/icons.ts`, mapeados a los glifos que el skin prefiera.
- `skin.json` — el branding del build: `appName`, `tagline`, `logoLetter`, `brandUppercase`, `binary`, `mcpServer`, `windowTitle`, `htmlTitle`, `windowBackground`, `theme` (`dark` o `light`).

Construye la UI o la app de escritorio completa con un skin:

```bash
cd frontend
VITE_SKIN=proof npm run build

# app de escritorio completa con el branding del skin (binario, título de ventana, fondo, tema)
./scripts/build-skin.sh proof

# ejecutable Windows con el branding del skin (default o sdevtool)
./scripts/build-windows.sh sdevtool          # macOS, Linux o Git Bash
.\scripts\build-windows.ps1 -Skin sdevtool   # Windows PowerShell
```

Si `VITE_SKIN` no está definido, o `build-skin.sh` (o `build-windows.sh`/`build-windows.ps1`) no recibe skin, se usa `src/skins/default`. `build-windows.sh` y `build-windows.ps1` generan `build/bin/<binario>.exe` y aceptan `--arch amd64|arm64` (`-Arch amd64|arm64` en PowerShell) y `--nsis`/`-Installer` para generar el instalador NSIS. El build de Windows ubica los controles de ventana personalizados a la derecha del header. El skin `proof` existe para verificar la frontera (paleta azul, tipografías del sistema, glifos distintos).

---

## Licencia

Este proyecto está licenciado bajo la **GNU General Public License v3.0 (GPL-3.0)**.

Consulta el archivo [LICENSE](LICENSE) para ver los términos y condiciones completos de la licencia.

---

<p align="center">
  <strong>KYBERIX // ADVANCED TACTICAL SOFTWARE</strong><br />
  <em>Potenciando a desarrolladores y agentes de IA con conectividad robusta y sin compromisos a bases de datos.</em>
</p>
