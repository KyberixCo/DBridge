Investigación técnica de Engram MCP: arquitectura, memoria persistente y lecciones para una implementación propia
Alcance, versión analizada y conclusión ejecutiva
La referencia más segura para analizar comportamiento publicado es Engram v3.7.2, tag que apunta al commit completo c6ba9e3c0e98ffa0d5591481d8670a575e7b70b0, publicado el 14 de noviembre de 2026. Esa release declara explícitamente que fue un cambio de packaging y que el runtime de servidor, store y protocolo no cambió respecto de v3.7.1. El repositorio main ha seguido recibiendo commits después de esa release, por lo que en este informe uso el commit c6ba9e3… como baseline de código ejecutable estable y trato documentación/issues posteriores como estado de main, diseño futuro o evidencia de límites, según corresponda.

El diseño esencial de Engram es sorprendentemente sencillo: el LLM decide qué merece convertirse en memoria; Engram se concentra en identidad, persistencia, búsqueda, lifecycle, deduplicación, relaciones, sincronización y contratos de herramientas. No hay un pipeline central que capture todos los mensajes, calcule embeddings y use otro LLM para resumirlos. El datastore local autoritativo es SQLite, con FTS5 para recuperación textual, y el mismo core se expone mediante MCP, HTTP, CLI y TUI.

La parte más interesante para una aplicación propia no es realmente “usar SQLite en vez de Pinecone”. Son cuatro decisiones combinadas:

Memoria curada por el agente, no logging exhaustivo.
Identidad fuerte de proyecto/sesión, para evitar que una memoria termine en el namespace incorrecto.
Progressive disclosure, para no consumir contexto con blobs completos innecesariamente.
Memorias como conocimiento versionable, con dedupe, topic_key, lifecycle, relaciones y sincronización, en vez de tratar cada recuerdo como un chunk inmutable.
La arquitectura de alto nivel puede resumirse así:

Agente / IDE / coding assistant

Plugin o integración host

MCP stdio

HTTP local

CLI / TUI

Engram Core

Project & Session Resolution

Memory Store

Relations / Conflict Detection

Sync Journal / Autosync

SQLite

FTS5

Git chunks

Engram Cloud opcional



Show code
Engram lo describe precisamente como un único core local con interfaces delgadas alrededor, y asigna internal/store como autoridad de persistencia, internal/mcp como autoridad de herramientas para agentes, internal/server como API local y internal/sync / internal/cloud como mecanismos de replicación.

Arquitectura interna, stack y reparto de responsabilidades
Stack
En la release estable analizada, el módulo es github.com/Gentleman-Programming/engram/v3, requiere Go 1.26.11, utiliza mark3labs/mcp-go v0.44.0 para MCP y modernc.org/sqlite v1.58.0 con modernc.org/libc v1.75.6 para disponer de SQLite puro Go, sin CGO. Bubble Tea, Bubbles y Lip Gloss implementan la TUI. pgx/v5 está incluido para la parte de infraestructura PostgreSQL/cloud. Todo esto puede verificarse directamente en go.mod del commit v3.7.2.

El resultado práctico del SQLite puro Go es una propiedad de producto importante: el core local puede distribuirse como un binario sin obligar al usuario a mantener Python, Node, Chroma, Docker o un servicio de embeddings. El README presenta justamente esa reducción de superficie operacional como uno de los objetivos centrales del proyecto.

Core versus agente
Aquí está una de las distinciones más importantes si quieres copiar la idea.

El servidor no “comprende” el trabajo del usuario. Para una memoria normal, el agente ya posee la conversación, el razonamiento y los resultados del trabajo. Se le instruye para producir una observación estructurada y llamar mem_save. El servidor valida la identidad, sanitiza, deduplica, persiste, indexa y busca posibles conflictos. La compresión semántica del contenido es responsabilidad del agente.

El reparto se parece a esto:

Responsabilidad	Agente / integración	Engram core
Decidir qué es importante	Sí	No
Redactar resumen semántico	Sí	No
Seleccionar tipo/título	Sí	Valida
Resolver proyecto real	Puede aportar contexto	Sí
Redactar <private>	Plugin también	Sí, nuevamente
Dedupe	No	Sí
Upsert por tópico	No	Sí
FTS / ranking	No	Sí
Detectar candidatos de conflicto	No	Sí
Juzgar significado de un conflicto	Agente	Persiste el juicio
Control de sesión	Host/agente inicia eventos	Core mantiene estado
Sincronización	No	Sí
Inyección de protocolo de memoria	Plugin/host	Core expone instrucciones MCP

La documentación del proyecto es explícita en que la capa plugin traduce eventos del host pero no debe duplicar la política durable del store.

Plugins versus MCP puro
Engram puede funcionar en modalidad MCP local pura: el host ejecuta engram mcp --tools=core mediante stdio y el proceso abre el SQLite local. En este modo no necesitas daemon HTTP ni cuenta cloud. Sin embargo, las integraciones específicas aportan lifecycle hooks que MCP por sí solo no puede garantizar: captura al comienzo/cierre de sesión, prompt injection, recuperación tras compaction y otros eventos específicos del host.

Esto es una lección importante para una implementación propia: MCP define herramientas, pero no define por sí mismo el lifecycle de conversación de cada agente. Si necesitas garantizar captura en SessionStart, PreCompact, SessionEnd, etc., necesitas un adapter por host o algún lifecycle propio de tu aplicación. Engram mantiene precisamente esa separación.

Modelo de memoria, persistencia, búsqueda y lifecycle
Modelo de datos
El schema documentado contiene bastante más que una tabla memories. Las entidades principales son: sessions, observations, user_prompts, índices FTS, relaciones entre memorias, estado de sync, journal de mutaciones, tombstones y metadata de finalización. La autoridad efectiva del schema es Store.migrate en internal/store/store.go.

El núcleo conceptual puede reducirse a:

text
Copy
sessions
  id TEXT PK
  project
  directory
  started_at
  ended_at
  summary
  runtime_lease_expires_at

observations
  id INTEGER PK
  sync_id
  session_id
  type
  title
  content
  project
  scope
  topic_key
  normalized_hash
  revision_count
  duplicate_count
  last_seen_at
  pinned
  review_after
  expires_at
  embedding
  embedding_model
  embedding_created_at
  created_at
  updated_at
  deleted_at

user_prompts
  id
  sync_id
  session_id
  content
  project
  created_at

memory_relations
  source
  target
  relation
  judgment_status
  reason/evidence/confidence
  provenance
El schema real incluye además tablas y metadata para sync, tombstones, versiones e importación.

Una distinción valiosa es que prompt y memoria no son la misma entidad. El prompt conserva parte del “por qué el usuario estaba haciendo esto”; la observación conserva una conclusión ya sintetizada. Engram no vincula obligatoriamente el prompt capturado con un observation_id: puede asociarlos por sesión/proyecto, pero son registros independientes.

Dedupe y memoria evolutiva
mem_save implementa dos comportamientos diferentes:

Dedupe temporal de duplicados exactos. Se calcula una identidad basada en contenido normalizado más proyecto, scope, tipo y título dentro de una ventana temporal. Cuando coincide, Engram no crea indiscriminadamente otra observación.

Upsert semánticamente explícito mediante topic_key. Si una memoria representa un tópico que evoluciona —por ejemplo architecture/auth-model— el agente puede proporcionar un topic_key. Engram actualiza la observación correspondiente a project + scope + topic_key, incrementa revision_count y atribuye la nueva versión a la sesión que realizó el cambio.

Esta segunda idea es particularmente buena. Un sistema RAG ingenuo tiende a terminar con:

text
Copy
"Usamos JWT"
"Ahora usamos sessions"
"Decidimos cambiar de JWT a OAuth"
"OAuth fallaba; volvimos a sessions"
...
Engram permite modelar una memoria que evoluciona y conservar además historial de versiones. mem_get_observation(include_history=true) puede recuperar snapshots previos, con paginación cuando hay más de 50 versiones.

FTS5, indexación y ranking
Engram utiliza una tabla virtual observations_fts, sincronizada mediante triggers, que indexa title, content, tool_name, type, project y topic_key. Hay una segunda tabla FTS para prompts.

La implementación actual documentada usa FTS5 con matching por trigramas, normalización para búsqueda accent-insensitive y un fallback para queries demasiado cortas para trigramas. La consulta se sanitiza para evitar que input arbitrario se interprete como sintaxis FTS5.

En la detección de posibles conflictos, el store usa el ranking BM25 de FTS5. El CandidateOptions del código establece que scores menores son mejores y permite un límite BM25 máximo. La búsqueda de candidatos aplica además un filtro de relevancia por título/topic antes de materializar resultados. El filtro acepta candidatos si comparten topic_key, si comparten al menos dos términos significativos de título, o si ambos títulos reducen al mismo término significativo único.

El flujo de un save es aproximadamente:

Relation detector
FTS5
Store
Project Resolver
MCP
Agente
Relation detector
FTS5
Store
Project Resolver
MCP
Agente
mem_save(title,type,content,...)
resolver proyecto / sesión
canonical project
AddObservation(...)
redactar + limitar bytes
dedupe / topic_key upsert
trigger/index update
observation
FindCandidates(observation)
query lexical + BM25
candidatos
crear pending relations
saved + candidates / judgment_required


Show code
El detalle interesante es que el save y el conflict detection tienen semánticas de fallo distintas. Si guardar la observación funciona pero la búsqueda/inserción de candidatos falla, la memoria permanece guardada; la respuesta señala candidate_detection_status: incomplete. No se revierte la memoria por fallar una función secundaria de análisis.

Conflict surfacing
Este mecanismo es una de las features menos obvias y más interesantes de Engram. Después de guardar una memoria, Engram busca recuerdos lexicalmente relacionados y crea relaciones pending. El agente puede leer los recuerdos y decidir si son related, compatible, scoped, conflicts_with, supersedes o not_conflict. Engram persiste el juicio y posteriormente lo muestra durante search.

El servidor no intenta fingir semántica que no posee: encuentra candidatos con FTS, pero delega la interpretación al LLM que ya está atendiendo al usuario. mem_compare hace explícito ese patrón: el agente compara dos memorias semánticamente y manda al core el verdict para persistirlo.

Contexto y presupuesto de tokens
Engram emplea progressive disclosure en lugar de enviar todas las memorias relevantes completas. El patrón documentado es:

mem_search → mem_timeline → mem_get_observation.

Además, mem_context tiene un budget predeterminado de 16 KiB y un máximo configurable de 64 KiB para la respuesta MCP. Puede usar compact=true para eliminar previews de contenido y conservar tipos/títulos. También limita el número de pinned observations y trunca de forma segura en UTF-8.

Esto es más importante de lo que parece. Un memory system no debería optimizar únicamente recall; también debe optimizar recall útil por token introducido en el modelo. Engram hace de ese presupuesto una propiedad explícita del API.

Herramientas MCP, sesiones, captura, sincronización y seguridad
Inventario MCP
La documentación actual enumera 27 herramientas en el profile all; el código estable organiza profiles como agent, admin y el conjunto completo. El registro real de tools está en internal/mcp/mcp.go del commit estable. El mismo archivo genera dinámicamente instrucciones para que el cliente sepa cuáles herramientas son core y cuáles deben cargarse bajo demanda.

La superficie funcional se puede agrupar así:

Área	Tools relevantes	Contrato principal
Escritura	mem_save, mem_update, mem_delete, mem_consolidate	conocimiento durable
Recall	mem_search, mem_get_observation, mem_timeline, mem_context	recuperación progresiva
Prompts	mem_save_prompt, mem_search_prompts	intención histórica
Sesión	mem_session_start, mem_session_end, mem_session_summary, mem_session_finalize	lifecycle/handoff
Relaciones	mem_judge, mem_judge_many, mem_compare	contradicciones/supersession
Lifecycle	mem_review, mem_pin, mem_unpin	relevancia temporal/local
Proyecto	mem_current_project, mem_list_projects, mem_merge_projects	namespace
Automatización	mem_capture_passive, mem_suggest_topic_key	captura auxiliar
Operación	mem_stats, mem_doctor	diagnostics

La documentación oficial identifica schemas y comportamiento de cada tool y declara internal/mcp/mcp.go como autoridad de los input schemas. Además existe un fixture internal/mcp/testdata/tool-contract-v1.json usado como baseline contractual test-enforced.

Un mem_save conceptual sería:

json
Copy
{
  "title": "Elegimos optimistic locking en checkout",
  "type": "decision",
  "scope": "project",
  "topic_key": "architecture/checkout-concurrency",
  "content": "**What** ...\n**Why** ...\n**Where** ...\n**Learned** ...",
  "capture_prompt": true
}
Los tipos documentados para esta tool incluyen decision, architecture, bugfix, pattern, config, discovery y learning; scope puede ser project, personal o global.

mem_search soporta query, filtros de tipo/proyecto/scope, límite y búsqueda cross-project explícita. mem_context añade budget y modalidad compacta. mem_get_observation exige un ID y puede recuperar historia de versiones.

Lifecycle de sesiones
Las sesiones agrupan observaciones y prompts y tienen started_at, ended_at, summary y metadata de ownership/runtime. Una sesión terminada no puede reabrirse con el mismo ID.

Engram mantiene dos conceptos distintos:

mem_session_summary genera una memoria-resumen estructurada.

mem_session_finalize guarda el resumen y cierra una sesión existente atómicamente en una transacción SQLite.

La estructura sugerida del resumen es:

text
Copy
## Goal
## Instructions
## Discoveries
## Accomplished
## Next Steps
## Relevant Files

Esta separación evita inferir que “si existe una observación con aspecto de summary, la sesión ya está cerrada”. Incluso existe session_finalizations como journal local de reintentos de finalización.

Compaction resilience
En integraciones con lifecycle hooks, Engram intenta que una compactación del contexto del agente no rompa continuidad. La documentación describe instrucciones post-compaction que guardan el resumen compactado y posteriormente recuperan contexto cuando el host lo requiere. Sin integración específica del host, estas garantías no aparecen mágicamente por usar MCP.

El insight arquitectónico es útil para tu aplicación: la memoria persistente y la supervivencia a compaction son problemas diferentes. La primera pertenece al store. La segunda requiere observar eventos del runtime del agente.

Resolución de proyecto
Engram presta mucha atención a evitar “project drift”. La cadena de resolución considera .engram/config.json, metadata del repositorio Git y su remote/root, repos hijos y finalmente el basename del cwd. Los nombres se normalizan Unicode NFC, lowercase y trim.

Este aspecto es bastante especial. Muchos memory systems tienen sólo user_id/namespace; Engram trata la identidad del repo como una entidad que puede ser ambigua y se niega a inventarla durante una escritura. Incluso mem_current_project devuelve una respuesta exitosa con available_projects cuando el cwd es ambiguo, para que el agente pueda resolverlo explícitamente.

Para updates y deletes, el caller debe enviar expected_project; la comparación ocurre dentro de la misma transacción que la mutación. Los maintainers aclaran que esto es una consistency check de ownership, no autenticación/autorización.

Privacidad
El mecanismo <private>...</private> aplica redacción en dos capas: plugin y store. Así, incluso si un plugin falla en sanitizar, AddObservation / AddPrompt vuelven a procesar el contenido antes de persistirlo.

Esto no convierte Engram en un DLP completo. La propia documentación advierte que observaciones y sesiones pueden contener secretos y que un chunk enviado a Git puede quedar permanentemente en el historial. Los prompts se excluyen por defecto de Git Sync, pero eso no garantiza que el resto del chunk sea seguro.

Concurrencia
SQLite está configurado con WAL, busy_timeout=5000ms, synchronous=NORMAL y foreign keys habilitadas. Engram rechaza data directories conocidos como NFS o SMB/CIFS porque SQLite WAL no es seguro allí.

Históricamente el proyecto sufrió contention cuando múltiples procesos intentaban escribir directamente al mismo SQLite; el maintainership introdujo serialización explícita de writes MCP y mecanismos de locking. Issues posteriores muestran que la concurrencia multi-agent ha sido un área real de ingeniería, no una propiedad gratuita de WAL.

Para una implementación propia, la conclusión no debería ser “SQLite no escala”, sino “un datastore embedded necesita una estrategia de single-writer/serialized-writer explícita cuando múltiples agentes pueden escribir a la vez”. WAL mejora concurrencia de lectura; no elimina la serialización fundamental de writes.

Git Sync y Cloud
Git Sync usa chunks JSONL comprimidos y un manifest.json. Cada sync produce un chunk nuevo; los chunks existentes son inmutables, se identifican por hash y cada uno se importa una única vez. Ese diseño evita que varios developers editen el mismo archivo de memoria continuamente.

text
Copy
.engram/
├── manifest.json
├── chunks/
│   ├── <hash>.jsonl.gz
│   └── <hash>.jsonl.gz
└── engram.db   # local, gitignored

Cloud autosync utiliza un journal durable de sync_mutations: un write local registra primero la mutación en SQLite, un manager de background adquiere un lease, realiza push/pull y aplica mutaciones descargadas. El tráfico de red vive en su propia goroutine y no mantiene locks compartidos con el write path local.

Este patrón merece copiarse: outbox durable + asynchronous replication, en lugar de convertir el cloud request en parte de la transacción de memoria local.

Qué hace especial a Engram, qué está realmente implementado y qué no
Memoria deliberada en vez de transcript storage
Engram rechaza deliberadamente guardar el firehose de tool calls. El agente guarda conocimiento que considera durable: decisiones, causas raíz, configuraciones, convenciones, discoveries y state de handoff. La motivación declarada es evitar ruido, bloat y peores resultados FTS.

Esto tiene un tradeoff claro: reduce volumen y aumenta densidad semántica, pero confía mucho más en que el agente recuerde guardar lo importante.

Agent-driven compression
No existe un LLM auxiliar obligatorio para condensar cada interacción. El agente que ya está ejecutando el trabajo produce las memorias. Esto reduce coste, latencia e infraestructura y preserva contexto que un background summarizer quizá no tenga.

La contrapartida es que calidad y consistencia de las memorias dependen del modelo y de sus instrucciones.

Conflict surfacing en lugar de overwrite ciego
Cuando surge conocimiento potencialmente incompatible, Engram conserva una relación explícita entre dos observaciones y deja que el agente clasifique el vínculo. Esto es más rico que “último chunk gana” pero mucho más barato que mantener desde el primer día un knowledge graph semántico completo.

topic_key como primitive de consolidación
topic_key transforma la memoria de una colección append-only a un conjunto de conceptos que pueden evolucionar. Es una primitive muy reutilizable en una app propia, porque separa:

text
Copy
event identity     !=     conceptual identity
Un bugfix único puede ser append-only; una decisión como “modelo de autenticación” probablemente deba evolucionar.

Lifecycle explícito
review_after, pinning, soft deletes, version history, relations y consolidation hacen que una memoria tenga estado, no sólo texto. La documentación incluso mantiene ciclos de review y preserva review_after al sincronizar.

Implementado versus anunciado o incompleto
Hay que evitar una confusión importante: aunque el schema contiene columnas embedding, embedding_model y embedding_created_at, la búsqueda semántica vectorial general no forma parte del mecanismo principal implementado. El issue de semantic search sigue describiendo generación de embeddings, vector index e hybrid scoring como trabajo pendiente/diseño; los campos se reservaron anticipadamente.

Por tanto:

Capacidad	Estado observado
SQLite local	Implementado
FTS5 / trigram lexical retrieval	Implementado
BM25	Implementado
Dedupe	Implementado
topic_key upsert	Implementado
Historial de observaciones	Implementado
Conflict candidates	Implementado
LLM judgment mediante agente	Implementado
Search vectorial general	No es el mecanismo actual; diseño/propuesta
Campos embedding	Implementados como schema reservado
Git sync	Implementado
Cloud mutation sync	Implementado/opcional
Consolidation	Implementado en Go MCP
Consolidation en Pi/HTTP	No incluido en ese contrato
Auto-captura de todos los tool calls	Deliberadamente no implementada

La documentación de consolidation señala además que esa operación no añade Pi-native tools ni HTTP route y requiere preview + fingerprint antes de una mutación destructiva.

Límites y tradeoffs observables
FTS5 funciona muy bien cuando el usuario y la memoria comparten términos, nombres de archivos, tecnologías o conceptos explícitos. Pierde recall cuando hay fuerte paraphrase semántica sin solapamiento léxico; precisamente ese gap motiva el issue de semantic search.

Los conflict scans han mostrado problemas de performance en stores grandes porque pueden ejecutar una consulta de candidatos por observación. Hay issues que documentaron degradaciones al usar trigram FTS en scans de miles de memorias. Eso no invalida el mecanismo, pero muestra que los jobs globales O(N × search) necesitan cuidado.

También existe evidencia reciente de stores multi-gigabyte donde /context y diagnostics pueden volverse costosos; esto refuerza que una implementación inspirada en Engram debería diseñar desde el principio benchmarks por cardinalidad y budgets de lectura.

Comparación con RAG vectorial y otros sistemas de memoria
Engram es más parecido a un knowledge journal curado que a un RAG documental clásico.

En RAG vectorial convencional suele ocurrir:

text
Copy
documentos/mensajes
       ↓
chunking
       ↓
embeddings
       ↓
vector store
       ↓
top-k similarity
       ↓
contexto del LLM
Engram se parece más a:

text
Copy
experiencia del agente
       ↓
selección + compresión semántica por el agente
       ↓
observation estructurada
       ↓
dedupe / versionado / lifecycle
       ↓
FTS + metadata
       ↓
progressive retrieval
Engram evita el coste de embedding y vector DB, y su contenido ya llega comprimido semánticamente. La consecuencia es que retrieval depende mucho más de lexical overlap y de buenos títulos/topic keys.

Letta adopta un modelo diferente: dispone de memory blocks persistentes que permanecen siempre visibles en el contexto, archival memory recuperable bajo demanda y mecanismos externos de RAG para datasets grandes. Eso favorece agentes con “core memory” explícita y continuamente editable, mientras Engram mantiene la mayoría del conocimiento fuera del contexto y lo recupera sólo cuando es necesario.

Graphiti/Zep se va bastante más lejos en estructura semántica: modela episodios, entidades, facts y relaciones temporales, e integra búsqueda vectorial, BM25 y traversals de graph. Su objetivo es representar explícitamente cómo cambian los hechos a lo largo del tiempo; Engram representa evolución principalmente mediante observaciones, revisiones y relaciones entre memorias.

La diferencia arquitectónica puede resumirse así:

Enfoque	Unidad primaria	Retrieval	Evolución
RAG clásico	chunk	embeddings	reemplazo/reindex
Engram	observación curada	FTS/BM25 + filtros	topic_key, versions, relations
Letta	memory block / archival item	always-in-context + tool retrieval	agent edits
Graphiti/Zep	episode/entity/fact/edge	vector + BM25 + graph + temporal	temporal fact invalidation


Para una aplicación que sólo necesita recordar decisiones, preferencias, discoveries y state operativo, empezar por Engram-like suele ser mucho más simple que introducir inmediatamente embeddings + graph DB + extraction LLM. Cuando el dominio exige preguntas como “¿qué relación semántica existe entre A y B aunque jamás usaron las mismas palabras?” o “¿qué era cierto exactamente el 14 de mayo?”, un modelo hybrid/vectorial/temporal como Graphiti empieza a justificar su complejidad. Esta última conclusión es una inferencia arquitectónica basada en los mecanismos documentados de ambos diseños.

Arquitectura de referencia para una solución inspirada en Engram
Núcleo agnóstico al stack
Para una implementación propia separaría siete componentes lógicos:

Agent Adapter

Memory API / MCP Gateway

Identity Resolver

Write Coordinator

Redaction / Validation

Dedupe & Revision Engine

Transactional Store

Lexical Index

Relations

Sync Outbox

Retrieval Engine

Context Budgeter

Replication Worker

Optional Embedding Worker

Vector Index



Show code
La principal regla debería ser:

text
Copy
durable policy belongs to the memory core;
agent/host adapters only translate lifecycle events.
Es exactamente el boundary que Engram intenta mantener entre internal/store, internal/mcp y los plugins.

Esquema mínimo recomendado
Un MVP razonable podría empezar con:

sql
Copy
CREATE TABLE sessions (
  id            TEXT PRIMARY KEY,
  namespace     TEXT NOT NULL,
  started_at    TIMESTAMP NOT NULL,
  ended_at      TIMESTAMP,
  summary       TEXT
);

CREATE TABLE memories (
  id              INTEGER PRIMARY KEY,
  public_id       TEXT UNIQUE NOT NULL,
  session_id      TEXT,
  namespace       TEXT NOT NULL,
  scope           TEXT NOT NULL,
  kind            TEXT NOT NULL,
  title           TEXT NOT NULL,
  content         TEXT NOT NULL,
  topic_key       TEXT,
  normalized_hash TEXT NOT NULL,
  revision        INTEGER NOT NULL DEFAULT 1,
  duplicate_count INTEGER NOT NULL DEFAULT 0,
  created_at      TIMESTAMP NOT NULL,
  updated_at      TIMESTAMP NOT NULL,
  deleted_at      TIMESTAMP,
  review_after    TIMESTAMP,
  FOREIGN KEY(session_id) REFERENCES sessions(id)
);

CREATE TABLE memory_versions (
  memory_id   INTEGER NOT NULL,
  version     INTEGER NOT NULL,
  title       TEXT NOT NULL,
  content     TEXT NOT NULL,
  created_at  TIMESTAMP NOT NULL,
  PRIMARY KEY(memory_id, version)
);

CREATE TABLE memory_relations (
  id            TEXT PRIMARY KEY,
  source_id     INTEGER NOT NULL,
  target_id     INTEGER NOT NULL,
  relation      TEXT NOT NULL,
  status        TEXT NOT NULL,
  confidence    REAL,
  reasoning     TEXT,
  created_at    TIMESTAMP NOT NULL
);

CREATE TABLE user_prompts (
  id          INTEGER PRIMARY KEY,
  session_id  TEXT,
  namespace   TEXT NOT NULL,
  content     TEXT NOT NULL,
  created_at  TIMESTAMP NOT NULL
);

CREATE TABLE outbox (
  seq         INTEGER PRIMARY KEY AUTOINCREMENT,
  entity_type TEXT NOT NULL,
  entity_id   TEXT NOT NULL,
  operation   TEXT NOT NULL,
  payload     BLOB NOT NULL,
  created_at  TIMESTAMP NOT NULL,
  acked_at    TIMESTAMP
);
Después añadiría FTS sobre title, content, kind, namespace y topic_key. Esta separación sigue los primitives que demuestran utilidad en Engram: session, observation, prompt, version, relation y mutation journal.

Contratos API/MCP sugeridos
Para el MVP no copiaría las 27 tools. Empezaría con seis operaciones:

ts
Copy
type SaveMemoryRequest = {
  namespace?: string;       // mejor si se resuelve automáticamente
  sessionId?: string;
  title: string;
  kind: "decision" | "bugfix" | "architecture" |
        "pattern" | "config" | "discovery" | "learning";
  scope?: "project" | "personal" | "global";
  topicKey?: string;
  content: string;
};

type SearchMemoryRequest = {
  query: string;
  namespace?: string;
  scope?: string;
  kind?: string;
  limit?: number;
};

type MemoryContextRequest = {
  namespace?: string;
  maxBytes?: number;
  compact?: boolean;
};

type GetMemoryRequest = {
  id: string;
  includeHistory?: boolean;
};

type FinalizeSessionRequest = {
  sessionId: string;
  summary: string;
};

type JudgeRelationRequest = {
  relationId: string;
  relation:
    | "related"
    | "compatible"
    | "scoped"
    | "conflicts_with"
    | "supersedes"
    | "not_conflict";
  confidence?: number;
  reasoning?: string;
};
La filosofía sería copiar el shape del problema, no las APIs exactas.

Save pipeline
Pseudocódigo:

text
Copy
saveMemory(input, runtimeContext):

    identity = resolveNamespace(
        explicit=input.namespace,
        session=input.sessionId,
        runtime=runtimeContext
    )

    validate(identity, input)

    content = redact(input.content)
    content = utf8SafeLimit(content, MAX_MEMORY_BYTES)

    hash = canonicalHash(
        identity,
        input.scope,
        input.kind,
        normalize(input.title),
        normalize(content)
    )

    transaction:
        if input.topicKey exists:
            existing = findLatest(identity, scope, topicKey)

            if existing:
                appendVersion(existing)
                update existing with new content
                increment revision
                result = existing
            else:
                result = insertMemory(...)

        else if duplicateFound(hash, rollingWindow):
            increment duplicate_count
            update last_seen_at
            result = duplicate
        else:
            result = insertMemory(...)

        enqueueOutbox(result)

    candidates = lexicalConflictCandidates(
        result.title,
        result.topicKey,
        sameNamespace=true
    )

    persistPendingRelations(candidates)

    return {
       memory: compact(result),
       conflictCandidates: compact(candidates)
    }
Ese orden conserva dos propiedades buenas de Engram: la memoria durable no depende del conflict detector y las side effects de sync quedan en un journal transaccional.

Retrieval pipeline
text
Copy
search(query):
    lexical = ftsSearch(query)

    if semanticSearchEnabled:
        semantic = vectorSearch(embed(query))
        candidates = reciprocalRankFusion(lexical, semantic)
    else:
        candidates = lexical

    candidates = applyMetadataFilters(candidates)
    candidates = annotateRelations(candidates)
    return compactPreview(candidates)
Después:

text
Copy
search -> IDs/títulos/previews
timeline -> contexto temporal
get -> contenido completo
Ese escalonamiento reproduce una de las decisiones más sólidas de Engram: no pagues tokens por detalle hasta saber que lo necesitas.

Roadmap
MVP. Session IDs, namespace/project resolution, save, search, context, get, lexical index, dedupe hash, redaction, byte budgets y tests transaccionales. No embeddings todavía.

Evolución temprana. topic_key, version history, prompts separados, soft deletes, review lifecycle, pinning y session finalization atómica.

Memoria avanzada. Candidate relations + agent judgment, consolidation explícita con preview/fingerprint y outbox para replication.

Hybrid retrieval. Sólo después de medir falsos negativos lexicales: embeddings asíncronos y fusion lexical/vectorial. El propio desarrollo de Engram apunta en esta dirección pero todavía mantiene FTS como baseline.

Distribución. Sync incremental con outbox/cursors/tombstones; cloud opcional, no dependencia para el write local.

Criterios de prueba y evaluación
No evaluaría el sistema únicamente con “¿encuentra un texto?”. Hay que medir comportamiento de memoria.

Un conjunto mínimo de pruebas debería cubrir:

Propiedad	Test
Persistencia	restart del proceso conserva memoria
Project isolation	nunca devuelve memoria de otro namespace salvo request explícito
Dedupe	repetición exacta no crea N rows
Revision	mismo topic_key actualiza y conserva historia
Recall lexical	queries con términos parciales y variantes recuperan memoria
Precision	términos comunes no producen demasiados candidatos
Token efficiency	context nunca excede budget
UTF-8 safety	truncation no rompe codepoints
Privacy	contenido redactado nunca llega al DB/index
Atomicity	fallo entre memory write y outbox hace rollback
Concurrency	N agentes escribiendo no producen lost updates
Session lifecycle	finalized session no se reabre accidentalmente
Conflict relations	relaciones no cruzan namespaces
Sync replay	aplicar la misma mutation varias veces converge
Deletes	tombstones impiden resurrection obsoleta
Crash recovery	kill durante write/sync no corrompe estado

Para retrieval, construiría un dataset de tareas reales y mediría al menos Recall@k, MRR, tasa de “memory found but unnecessary”, bytes/tokens de contexto recuperados y porcentaje de queries que requieren get después del search. Si más adelante añades embeddings, compara FTS-only contra hybrid sobre exactamente el mismo corpus, en vez de asumir que vector search es automáticamente superior. La propuesta de semantic search de Engram señala precisamente la necesidad de medir el hybrid ranking contra la baseline lexical actual.

Finalmente, copiaría una práctica concreta de Engram: tests de contrato para las herramientas públicas. Su documentación identifica un fixture versionado de tool schemas y pruebas de runtime contract para evitar que una refactorización cambie silenciosamente la interfaz MCP.

La licencia del código de Engram es MIT, por lo que permite uso, modificación, distribución, sublicenciamiento y uso comercial siempre que se conserve el copyright y el aviso de licencia en las copias o porciones sustanciales. El proyecto separa esa licencia de sus marcas comerciales, por lo que reutilizar código no implica derecho a presentar un producto como oficial o afiliado con Engram. La licencia estable puede revisarse directamente en LICENSE del commit analizado.
