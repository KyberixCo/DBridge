// Strings for the Code explorer page. Error keys match the codes in app_code.go.

export interface CodeStrings {
  nav: string;
  title: string;
  description: string;
  choose: string;
  change: string;
  emptyTitle: string;
  emptyDesc: string;
  refresh: string;
  cancel: string;
  retry: string;
  back: string;
  loading: string;
  canceled: string;
  errors: {
    repository_changed: string;
    declaration_changed: string;
    index_failed: string;
    not_repository: string;
    root_forbidden: string;
    invalid_request: string;
    failed: string;
  };
  status: {
    root: string;
    refreshedAt: string;
    duration: string;
    files: string;
    declarations: string;
    references: string;
    omitted: string;
    omittedList: (shown: number, total: number) => string;
    partialList: (shown: number, total: number) => string;
    stale: string;
    partial: string;
    complete: string;
  };
  notice: { stale: string; incomplete: (omitted: number) => string; partial: (files: number) => string };
  tabSearch: string;
  tabFiles: string;
  searchPlaceholder: string;
  search: string;
  searchHint: string;
  noResults: string;
  noResultsIncomplete: string;
  truncated: string;
  rootFolder: string;
  folderEmpty: string;
  filesBelow: (n: number) => string;
  declarationCount: (n: number) => string;
  omittedFile: (reason: string) => string;
  partialFile: string;
  noDeclarations: string;
  pickDeclaration: string;
  noSource: string;
  sourceTruncated: string;
  confirmed: string;
  references: string;
  unprovenReferences: string;
  callers: string;
  unprovenCallers: string;
  calls: string;
  unresolvedCalls: string;
  unprovenHint: string;
  impact: string;
  impactHint: string;
  impactEmpty: string;
  depth: (n: number) => string;
  outside: string;
  none: string;
  noneIncomplete: string;
}

export const codeEn: CodeStrings = {
  nav: 'Code',
  title: 'Code explorer',
  description: 'Browse the declarations and relations of one local Git repository. Read only.',
  choose: 'Choose repository',
  change: 'Change repository',
  emptyTitle: 'No repository selected',
  emptyDesc: 'Choose the root folder of a Git repository to explore its code.',
  refresh: 'Refresh',
  cancel: 'Cancel',
  retry: 'Retry',
  back: 'Back',
  loading: 'Loading…',
  canceled: 'Query canceled.',
  errors: {
    repository_changed: 'The selected repository changed.',
    declaration_changed: 'The declaration moved or was removed. Search again.',
    index_failed: 'Could not index the repository. Check that its sources are readable and within the index limits.',
    not_repository: 'The folder must be the root of a Git repository or worktree (local Git is required).',
    root_forbidden: 'A home or filesystem root cannot be selected.',
    invalid_request: 'The request is not valid.',
    failed: 'The operation failed.',
  },
  status: {
    root: 'Repository',
    refreshedAt: 'Last successful refresh',
    duration: 'Duration',
    files: 'Files',
    declarations: 'Declarations',
    references: 'References',
    omitted: 'Omitted files',
    omittedList: (shown, total) => (shown < total ? `Omitted files (${shown} of ${total} listed)` : `Omitted files (${total})`),
    partialList: (shown, total) =>
      shown < total ? `Partially analyzed files (${shown} of ${total} listed)` : `Partially analyzed files (${total})`,
    stale: 'Out of date',
    partial: 'Partial index',
    complete: 'Up to date',
  },
  notice: {
    stale: 'The last refresh failed. This is the last valid snapshot and may be out of date.',
    incomplete: (omitted) => `Analysis incomplete: ${omitted} file(s) were not analyzed.`,
    partial: (files) => `Partial analysis: the parser could not read ${files} file(s) whole, so declarations or destinations may be missing.`,
  },
  tabSearch: 'Search',
  tabFiles: 'Files',
  searchPlaceholder: 'Symbol or word',
  search: 'Search',
  searchHint: 'Search declarations by symbol name or word.',
  noResults: 'No results.',
  noResultsIncomplete: 'No results in the analyzed files. The analysis is incomplete, so this does not mean it does not exist.',
  truncated: 'Only part of the results is shown.',
  rootFolder: 'root',
  folderEmpty: 'No indexed sources in this folder.',
  filesBelow: (n) => `${n} file(s)`,
  declarationCount: (n) => `${n} declaration(s)`,
  omittedFile: (reason) => `not analyzed: ${reason}`,
  partialFile: 'partial analysis',
  noDeclarations: 'No declarations in this file.',
  pickDeclaration: 'Select a declaration to see its code and relations.',
  noSource: 'The code is not available: the file changed or cannot be read. Refresh the index.',
  sourceTruncated: 'Code truncated.',
  confirmed: 'Confirmed',
  references: 'References',
  unprovenReferences: 'Same name, destination not proven',
  callers: 'Called by',
  unprovenCallers: 'Same-named calls, destination not proven',
  calls: 'Calls',
  unresolvedCalls: 'Calls with no known destination',
  unprovenHint: 'Static analysis could not prove where these point. They may or may not be related.',
  impact: 'Transitive impact',
  impactHint: 'Follows confirmed relations only, up to three levels.',
  impactEmpty: 'No confirmed impact was found. This does not prove that a change is safe.',
  depth: (n) => `level ${n}`,
  outside: 'outside any declaration',
  none: 'None found.',
  noneIncomplete: 'None found in the analyzed files (analysis incomplete).',
};

export const codeEs: CodeStrings = {
  nav: 'Código',
  title: 'Explorador de código',
  description: 'Recorre las declaraciones y relaciones de un repositorio Git local. Solo lectura.',
  choose: 'Elegir repositorio',
  change: 'Cambiar repositorio',
  emptyTitle: 'Ningún repositorio seleccionado',
  emptyDesc: 'Elige la carpeta raíz de un repositorio Git para explorar su código.',
  refresh: 'Refrescar',
  cancel: 'Cancelar',
  retry: 'Reintentar',
  back: 'Volver',
  loading: 'Cargando…',
  canceled: 'Consulta cancelada.',
  errors: {
    repository_changed: 'El repositorio seleccionado cambió.',
    declaration_changed: 'La declaración se movió o se eliminó. Vuelve a buscar.',
    index_failed: 'No se pudo indexar el repositorio. Comprueba que sus fuentes se puedan leer y no superen los límites del índice.',
    not_repository: 'La carpeta debe ser la raíz de un repositorio o worktree de Git (se requiere Git local).',
    root_forbidden: 'No se puede seleccionar la carpeta personal ni la raíz del sistema de archivos.',
    invalid_request: 'La petición no es válida.',
    failed: 'La operación falló.',
  },
  status: {
    root: 'Repositorio',
    refreshedAt: 'Último refresco correcto',
    duration: 'Duración',
    files: 'Archivos',
    declarations: 'Declaraciones',
    references: 'Referencias',
    omitted: 'Archivos omitidos',
    omittedList: (shown, total) => (shown < total ? `Archivos omitidos (${shown} de ${total} listados)` : `Archivos omitidos (${total})`),
    partialList: (shown, total) =>
      shown < total ? `Archivos con análisis parcial (${shown} de ${total} listados)` : `Archivos con análisis parcial (${total})`,
    stale: 'Desactualizado',
    partial: 'Índice parcial',
    complete: 'Al día',
  },
  notice: {
    stale: 'El último refresco falló. Esta es la última instantánea válida y puede estar desactualizada.',
    incomplete: (omitted) => `Análisis incompleto: ${omitted} archivo(s) sin analizar.`,
    partial: (files) => `Análisis parcial: el parser no pudo leer ${files} archivo(s) por completo; pueden faltar declaraciones o destinos.`,
  },
  tabSearch: 'Buscar',
  tabFiles: 'Archivos',
  searchPlaceholder: 'Símbolo o palabra',
  search: 'Buscar',
  searchHint: 'Busca declaraciones por nombre de símbolo o palabra.',
  noResults: 'Sin resultados.',
  noResultsIncomplete: 'Sin resultados en los archivos analizados. El análisis está incompleto, así que no significa que no exista.',
  truncated: 'Solo se muestra parte de los resultados.',
  rootFolder: 'raíz',
  folderEmpty: 'No hay fuentes indexadas en esta carpeta.',
  filesBelow: (n) => `${n} archivo(s)`,
  declarationCount: (n) => `${n} declaración(es)`,
  omittedFile: (reason) => `sin analizar: ${reason}`,
  partialFile: 'análisis parcial',
  noDeclarations: 'No hay declaraciones en este archivo.',
  pickDeclaration: 'Selecciona una declaración para ver su código y sus relaciones.',
  noSource: 'El código no está disponible: el archivo cambió o no se puede leer. Refresca el índice.',
  sourceTruncated: 'Código truncado.',
  confirmed: 'Confirmado',
  references: 'Referencias',
  unprovenReferences: 'Mismo nombre, destino sin demostrar',
  callers: 'Quién la llama',
  unprovenCallers: 'Llamadas con el mismo nombre, destino sin demostrar',
  calls: 'A qué llama',
  unresolvedCalls: 'Llamadas sin destino conocido',
  unprovenHint: 'El análisis estático no pudo demostrar a dónde apuntan. Pueden estar relacionadas o no.',
  impact: 'Impacto transitivo',
  impactHint: 'Solo sigue relaciones confirmadas, hasta tres niveles.',
  impactEmpty: 'No se encontró impacto confirmado. Esto no demuestra que un cambio sea seguro.',
  depth: (n) => `nivel ${n}`,
  outside: 'fuera de toda declaración',
  none: 'No se encontró ninguno.',
  noneIncomplete: 'No se encontró ninguno en los archivos analizados (análisis incompleto).',
};
