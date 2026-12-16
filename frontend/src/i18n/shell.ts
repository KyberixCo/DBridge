// Strings for the redesigned application shell (sidebar, overview, wizards,
// settings, activity filters). Existing feature strings stay in translations.ts.

export interface ShellStrings {
  common: {
    confirm: string;
    typeToConfirm: string;
    advanced: string;
    back: string;
    next: string;
    overview: string;
    settings: string;
    refresh: string;
    on: string;
    off: string;
    empty: string;
    viewAllActivity: string;
    stepOf: (step: number, total: number) => string;
  };
  nav: {
    overview: string;
    resources: string;
    databases: string;
    queryStudio: string;
    ssh: string;
    context: string;
    memory: string;
    rules: string;
    governance: string;
    policies: string;
    activity: string;
    settings: string;
  };
  status: {
    agent: string;
    noDb: string;
    sshCount: (n: number) => string;
    tooltip: string;
  };
  overview: {
    description: string;
    checklistTitle: string;
    stepAgent: string;
    stepAgentHint: string;
    stepAgentAction: string;
    stepResource: string;
    stepResourceHint: string;
    stepResourceAction: string;
    stepPolicy: string;
    stepPolicyHint: string;
    stepPolicyAction: string;
    mcpServer: string;
    requests: string;
    blocked: string;
    activeDb: string;
    noActiveDb: string;
    sshExposed: string;
    noSshExposed: string;
    policy: string;
    dbMode: string;
    plsql: string;
    recentActivity: string;
    noActivity: string;
  };
  databases: {
    openInQuery: string;
    setActive: string;
    activeForAgent: string;
    connectionInfo: string;
    noEncryption: string;
    sectionGeneral: string;
    sectionNetwork: string;
    sectionCredentials: string;
    advancedHint: string;
    autoDetect: string;
    wizardTitle: string;
    stepSource: string;
    stepDetails: string;
    stepTest: string;
    sourceQuestion: string;
    sourceManual: string;
    sourceManualDesc: string;
    sourceTns: string;
    sourceTnsDesc: string;
    sourceDbeaver: string;
    sourceDbeaverDesc: string;
    testOptional: string;
  };
  ssh: {
    exposeToAgent: string;
    exposedHint: string;
    notExposedHint: string;
    exposedCount: (exposed: number, total: number) => string;
    target: string;
    trustedAt: string;
    tabPolicy: string;
    noActivity: string;
    sectionConnection: string;
    sectionAuth: string;
    commandMode: string;
    filePolicy: string;
    allowFileWrite: string;
    allowFileTransfer: string;
    remoteRoots: string;
    remoteRootsHint: string;
    limitsHint: string;
    maxTransferMb: string;
    transferTimeout: string;
    zeroDefault: string;
    fullConfirmTitle: string;
    fullConfirmBtn: string;
    stepConnection: string;
    stepAuth: string;
    stepPolicy: string;
    stepSave: string;
    saveAndTest: string;
    saveAndTestHint: string;
    statusOk: string;
    statusVerify: string;
    statusMismatch: string;
    statusError: string;
  };
  query: {
    connection: string;
    selectConnection: string;
    manageConnections: string;
    file: string;
    stepHint: string;
    moreRunOptions: string;
    clearEditor: string;
    expandEditor: string;
    shrinkEditor: string;
  };
  policies: {
    testStatement: string;
    sampleDelete: string;
    sampleSelect: string;
  };
  activity: {
    typeAll: string;
    typeDatabase: string;
    typeSsh: string;
    typeMemory: string;
    typeApp: string;
    unknownClient: string;
  };
  settings: {
    description: string;
    mcpServer: string;
    running: string;
    transports: string;
    listening: string;
    sshExposed: string;
    applyRestart: string;
    restarted: (port: number) => string;
    inspection: string;
    manualConfig: string;
    manualConfigHint: string;
    language: string;
  };
}

export const shellEn: ShellStrings = {
  common: {
    confirm: 'Confirm',
    typeToConfirm: 'Type this to confirm:',
    advanced: 'Advanced',
    back: 'Back',
    next: 'Next',
    overview: 'Overview',
    settings: 'Settings',
    refresh: 'Refresh',
    on: 'On',
    off: 'Off',
    empty: '(empty)',
    viewAllActivity: 'View all activity',
    stepOf: (step, total) => `Step ${step} of ${total}`,
  },
  nav: {
    overview: 'Overview',
    resources: 'Resources',
    databases: 'Databases',
    queryStudio: 'Query Studio',
    ssh: 'SSH hosts',
    context: 'Context',
    memory: 'Memory',
    rules: 'Rules',
    governance: 'Governance',
    policies: 'Policies',
    activity: 'Activity',
    settings: 'Settings',
  },
  status: {
    agent: 'Agent',
    noDb: 'no DB',
    sshCount: (n) => `${n} SSH`,
    tooltip: 'What the agent can see right now. Click for the overview.',
  },
  overview: {
    description: 'What your agents can reach right now, and what they did recently.',
    checklistTitle: 'Get started',
    stepAgent: 'Connect an agent',
    stepAgentHint: 'Register DBridge in your AI client (Claude, VS Code, Cursor...).',
    stepAgentAction: 'Open settings',
    stepResource: 'Add a database or SSH host',
    stepResourceHint: 'Give the agent something to work with.',
    stepResourceAction: 'Add a database',
    stepPolicy: 'Review the security policy',
    stepPolicyHint: 'Check what the agent is allowed to run.',
    stepPolicyAction: 'Review policies',
    mcpServer: 'MCP server',
    requests: 'Requests',
    blocked: 'Blocked',
    activeDb: 'Active database',
    noActiveDb: 'No database is active. The agent has no SQL access.',
    sshExposed: 'SSH hosts exposed to the agent',
    noSshExposed: 'No SSH host is exposed.',
    policy: 'Security policy',
    dbMode: 'Database mode',
    plsql: 'PL/SQL',
    recentActivity: 'Recent activity',
    noActivity: 'No activity yet.',
  },
  databases: {
    openInQuery: 'Open in Query Studio',
    setActive: 'Set as active',
    activeForAgent: 'Active for the agent',
    connectionInfo: 'Connection',
    noEncryption: 'None',
    sectionGeneral: 'General',
    sectionNetwork: 'Network',
    sectionCredentials: 'Credentials',
    advancedHint: 'SSL and wallet',
    autoDetect: 'auto-detect',
    wizardTitle: 'New database',
    stepSource: 'Source',
    stepDetails: 'Details',
    stepTest: 'Test & save',
    sourceQuestion: 'How do you want to create this connection?',
    sourceManual: 'Manual',
    sourceManualDesc: 'Type host, port and service yourself.',
    sourceTns: 'TNS names',
    sourceTnsDesc: 'Pick an alias from tnsnames.ora.',
    sourceDbeaver: 'DBeaver',
    sourceDbeaverDesc: 'Import a connection from DBeaver.',
    testOptional: 'Optional, but recommended before saving.',
  },
  ssh: {
    exposeToAgent: 'Expose to agent',
    exposedHint: 'The agent can use this host within its policy.',
    notExposedHint: 'The agent cannot see this host.',
    exposedCount: (exposed, total) => `${exposed} of ${total} exposed to the agent.`,
    target: 'Target',
    trustedAt: 'Trusted on',
    tabPolicy: 'Policy',
    noActivity: 'No agent activity for this host yet.',
    sectionConnection: 'Connection',
    sectionAuth: 'Authentication',
    commandMode: 'Command mode',
    filePolicy: 'File access',
    allowFileWrite: 'Allow writing files',
    allowFileTransfer: 'Allow uploads and downloads',
    remoteRoots: 'Allowed remote folders',
    remoteRootsHint: 'One path per line. Leave empty to apply no folder restriction.',
    limitsHint: 'Timeouts, output and transfer limits',
    maxTransferMb: 'Max transfer (MB)',
    transferTimeout: 'Transfer timeout (s)',
    zeroDefault: '0 uses the default.',
    fullConfirmTitle: 'Enable full command mode',
    fullConfirmBtn: 'Enable full mode',
    stepConnection: 'Connection',
    stepAuth: 'Authentication',
    stepPolicy: 'Policy',
    stepSave: 'Save & test',
    saveAndTest: 'Save & test',
    saveAndTestHint: 'The host is saved and tested right away. You can pin its host key from the host page.',
    statusOk: 'OK',
    statusVerify: 'Verify host key',
    statusMismatch: 'Host key mismatch',
    statusError: 'Error',
  },
  query: {
    connection: 'Connection',
    selectConnection: 'Select a connection',
    manageConnections: 'Manage databases...',
    file: 'File',
    stepHint: 'run one, move on',
    moreRunOptions: 'More run options',
    clearEditor: 'Clear editor',
    expandEditor: 'Expand editor',
    shrinkEditor: 'Shrink editor',
  },
  policies: {
    testStatement: 'Test a statement',
    sampleDelete: 'Try a DELETE',
    sampleSelect: 'Try a SELECT',
  },
  activity: {
    typeAll: 'All',
    typeDatabase: 'Database',
    typeSsh: 'SSH',
    typeMemory: 'Memory & rules',
    typeApp: 'App',
    unknownClient: 'client',
  },
  settings: {
    description: 'MCP server, agent clients and interface language.',
    mcpServer: 'MCP server',
    running: 'Running',
    transports: 'Transports',
    listening: 'Listening on',
    sshExposed: 'SSH hosts exposed',
    applyRestart: 'Apply & restart',
    restarted: (port) => `Server restarted on port ${port}.`,
    inspection: 'Inspection mode',
    manualConfig: 'Manual configuration',
    manualConfigHint: 'Snippets for clients that cannot be configured automatically',
    language: 'Language',
  },
};

export const shellEs: ShellStrings = {
  common: {
    confirm: 'Confirmar',
    typeToConfirm: 'Escribe esto para confirmar:',
    advanced: 'Avanzado',
    back: 'Atrás',
    next: 'Siguiente',
    overview: 'Resumen',
    settings: 'Ajustes',
    refresh: 'Actualizar',
    on: 'Activado',
    off: 'Desactivado',
    empty: '(vacío)',
    viewAllActivity: 'Ver toda la actividad',
    stepOf: (step, total) => `Paso ${step} de ${total}`,
  },
  nav: {
    overview: 'Resumen',
    resources: 'Recursos',
    databases: 'Bases de datos',
    queryStudio: 'Query Studio',
    ssh: 'Hosts SSH',
    context: 'Contexto',
    memory: 'Memoria',
    rules: 'Reglas',
    governance: 'Gobierno',
    policies: 'Políticas',
    activity: 'Actividad',
    settings: 'Ajustes',
  },
  status: {
    agent: 'Agente',
    noDb: 'sin BD',
    sshCount: (n) => `${n} SSH`,
    tooltip: 'Lo que el agente puede ver ahora mismo. Haz clic para ir al resumen.',
  },
  overview: {
    description: 'A qué pueden acceder tus agentes ahora y qué han hecho recientemente.',
    checklistTitle: 'Primeros pasos',
    stepAgent: 'Conectar un agente',
    stepAgentHint: 'Registra DBridge en tu cliente de IA (Claude, VS Code, Cursor...).',
    stepAgentAction: 'Abrir ajustes',
    stepResource: 'Agregar una base de datos o un host SSH',
    stepResourceHint: 'Dale al agente algo con lo que trabajar.',
    stepResourceAction: 'Agregar base de datos',
    stepPolicy: 'Revisar la política de seguridad',
    stepPolicyHint: 'Verifica qué puede ejecutar el agente.',
    stepPolicyAction: 'Revisar políticas',
    mcpServer: 'Servidor MCP',
    requests: 'Solicitudes',
    blocked: 'Bloqueadas',
    activeDb: 'Base de datos activa',
    noActiveDb: 'No hay una base de datos activa. El agente no tiene acceso SQL.',
    sshExposed: 'Hosts SSH expuestos al agente',
    noSshExposed: 'Ningún host SSH está expuesto.',
    policy: 'Política de seguridad',
    dbMode: 'Modo de base de datos',
    plsql: 'PL/SQL',
    recentActivity: 'Actividad reciente',
    noActivity: 'Aún no hay actividad.',
  },
  databases: {
    openInQuery: 'Abrir en Query Studio',
    setActive: 'Establecer como activa',
    activeForAgent: 'Activa para el agente',
    connectionInfo: 'Conexión',
    noEncryption: 'Ninguno',
    sectionGeneral: 'General',
    sectionNetwork: 'Red',
    sectionCredentials: 'Credenciales',
    advancedHint: 'SSL y wallet',
    autoDetect: 'detección automática',
    wizardTitle: 'Nueva base de datos',
    stepSource: 'Origen',
    stepDetails: 'Detalles',
    stepTest: 'Probar y guardar',
    sourceQuestion: '¿Cómo quieres crear esta conexión?',
    sourceManual: 'Manual',
    sourceManualDesc: 'Escribe host, puerto y servicio.',
    sourceTns: 'TNS names',
    sourceTnsDesc: 'Elige un alias de tnsnames.ora.',
    sourceDbeaver: 'DBeaver',
    sourceDbeaverDesc: 'Importa una conexión desde DBeaver.',
    testOptional: 'Opcional, pero recomendado antes de guardar.',
  },
  ssh: {
    exposeToAgent: 'Exponer al agente',
    exposedHint: 'El agente puede usar este host dentro de su política.',
    notExposedHint: 'El agente no puede ver este host.',
    exposedCount: (exposed, total) => `${exposed} de ${total} expuestos al agente.`,
    target: 'Destino',
    trustedAt: 'Confiado el',
    tabPolicy: 'Política',
    noActivity: 'Aún no hay actividad del agente en este host.',
    sectionConnection: 'Conexión',
    sectionAuth: 'Autenticación',
    commandMode: 'Modo de comandos',
    filePolicy: 'Acceso a archivos',
    allowFileWrite: 'Permitir escribir archivos',
    allowFileTransfer: 'Permitir subidas y descargas',
    remoteRoots: 'Carpetas remotas permitidas',
    remoteRootsHint: 'Una ruta por línea. Déjalo vacío para no restringir carpetas.',
    limitsHint: 'Tiempos de espera y límites de salida y transferencia',
    maxTransferMb: 'Transferencia máx. (MB)',
    transferTimeout: 'Tiempo de transferencia (s)',
    zeroDefault: '0 usa el valor por defecto.',
    fullConfirmTitle: 'Activar modo completo de comandos',
    fullConfirmBtn: 'Activar modo completo',
    stepConnection: 'Conexión',
    stepAuth: 'Autenticación',
    stepPolicy: 'Política',
    stepSave: 'Guardar y probar',
    saveAndTest: 'Guardar y probar',
    saveAndTestHint: 'El host se guarda y se prueba de inmediato. Podrás fijar su clave de host desde la página del host.',
    statusOk: 'OK',
    statusVerify: 'Verificar clave de host',
    statusMismatch: 'La clave de host no coincide',
    statusError: 'Error',
  },
  query: {
    connection: 'Conexión',
    selectConnection: 'Selecciona una conexión',
    manageConnections: 'Gestionar bases de datos...',
    file: 'Archivo',
    stepHint: 'ejecuta una y avanza',
    moreRunOptions: 'Más opciones de ejecución',
    clearEditor: 'Limpiar editor',
    expandEditor: 'Expandir editor',
    shrinkEditor: 'Reducir editor',
  },
  policies: {
    testStatement: 'Probar una sentencia',
    sampleDelete: 'Probar un DELETE',
    sampleSelect: 'Probar un SELECT',
  },
  activity: {
    typeAll: 'Todo',
    typeDatabase: 'Base de datos',
    typeSsh: 'SSH',
    typeMemory: 'Memoria y reglas',
    typeApp: 'App',
    unknownClient: 'cliente',
  },
  settings: {
    description: 'Servidor MCP, clientes de agentes e idioma de la interfaz.',
    mcpServer: 'Servidor MCP',
    running: 'En ejecución',
    transports: 'Transportes',
    listening: 'Escuchando en',
    sshExposed: 'Hosts SSH expuestos',
    applyRestart: 'Aplicar y reiniciar',
    restarted: (port) => `Servidor reiniciado en el puerto ${port}.`,
    inspection: 'Modo de inspección',
    manualConfig: 'Configuración manual',
    manualConfigHint: 'Fragmentos para clientes que no se pueden configurar automáticamente',
    language: 'Idioma',
  },
};
