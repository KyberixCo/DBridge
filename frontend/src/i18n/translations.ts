import { ShellStrings, shellEn, shellEs } from './shell';
import { CodeStrings, codeEn, codeEs } from './code';

export type Language = 'en' | 'es';

export interface Translations {
  shell: ShellStrings;
  code: CodeStrings;
  common: {
    oracleAiBridge: string;
    cancel: string;
    save: string;
    delete: string;
    edit: string;
    test: string;
    active: string;
    error: string;
    success: string;
    loading: string;
    clear: string;
    copy: string;
    copied: string;
    keychainError: string;
    close: string;
    all: string;
  };
  header: {
    navConnections: string;
    navQueries: string;
    navSecurity: string;
    navAudit: string;
    navSsh: string;
    navMemory: string;
    navHardening: string;
    dbTarget: string;
    noDbTarget: string;
    mcpOnline: string;
    mcpOffline: string;
    mcpConfigBtn: string;
    secReadOnly: string;
    secPermissive: string;
  };
  connections: {
    subsystem: string;
    configuredCount: (count: number) => string;
    title: string;
    description: string;
    newConnectionBtn: string;
    noConnectionsTitle: string;
    noConnectionsDesc: string;
    setupFirstBtn: string;
    activeInMcp: string;
    activateBtn: string;
    activateTooltip: string;
    hostPort: string;
    user: string;
    encryption: string;
    testBtn: string;
    testing: string;
    testOk: string;
    testError: string;
    editTooltip: string;
    deleteTooltip: string;
    confirmDelete: string;
  };
  modal: {
    newTitle: string;
    editTitle: string;
    nameLabel: string;
    namePlaceholder: string;
    hostLabel: string;
    portLabel: string;
    idTypeLabel: string;
    serviceNameOption: string;
    sidOption: string;
    serviceNameLabel: string;
    sidLabel: string;
    usernameLabel: string;
    passwordLabel: string;
    passwordVaultNotice: string;
    sslLabel: string;
    walletLabel: string;
    walletPlaceholder: string;
    walletNotice: string;
    requiredFieldsError: string;
    hostUserRequiredError: string;
    testBtn: string;
    testingBtn: string;
    saveBtn: string;
    savingBtn: string;
    tnsSectionTitle: string;
    tnsImportBtn: string;
    tnsDetectedLabel: string;
    tnsSelectAliasPlaceholder: string;
    tnsAliasesLoaded: (count: number) => string;
    tnsNotice: string;
    dbeaverSectionTitle: string;
    dbeaverImportBtn: string;
    dbeaverDetectedLabel: string;
    dbeaverSelectConnPlaceholder: string;
    dbeaverConnsLoaded: (count: number) => string;
    dbeaverNotice: string;
    importToggleLabel: string;
    importTabTns: string;
    importTabDbeaver: string;
  };
  queryStudio: {
    subsystem: string;
    title: string;
    description: string;
    schemaTitle: string;
    searchSchemaPlaceholder: string;
    loadingSchema: string;
    emptySchema: string;
    tablesHeader: string;
    viewsHeader: string;
    proceduresHeader: string;
    tabSql: string;
    tabPlsql: string;
    runSqlBtn: string;
    runPlsqlBtn: string;
    runningBtn: string;
    exportCsvBtn: string;
    noActiveDb: string;
    executionTelemetry: (rows: number, ms: number) => string;
    plsqlSuccess: (ms: number) => string;
    plsqlConsoleTitle: string;
    clearConsole: string;
    noDbmsOutput: string;
    tableColumnsTitle: (table: string) => string;
    colName: string;
    colType: string;
    colNullable: string;
    colPk: string;
    emptyResults: string;
    openScriptBtn: string;
    saveScriptBtn: string;
    saveAsScriptBtn: string;
    runCurrentBtn: string;
    runSelectionBtn: string;
    runStepBtn: string;
    runScriptBtn: string;
    statementCounter: (curr: number, total: number) => string;
    scriptResultsTitle: string;
    noFileLoaded: string;
    cursorPos: (line: number, col: number) => string;
    statementsDetected: (count: number) => string;
    clearBuffer: string;
    shortcutHint: string;
  };
  security: {
    subsystem: string;
    title: string;
    description: string;
    policyModeTitle: string;
    policyModeDesc: string;
    modeReadOnly: string;
    modeReadOnlyDesc: string;
    modePermissive: string;
    modePermissiveDesc: string;
    plsqlSwitchTitle: string;
    plsqlSwitchDesc: string;
    plsqlEnabled: string;
    plsqlDisabled: string;
    maxRowsTitle: string;
    maxRowsDesc: string;
    blockedKeywordsTitle: string;
    blockedKeywordsDesc: string;
    addKeywordPlaceholder: string;
    addBtn: string;
    resetDefaultsBtn: string;
    savePolicyBtn: string;
    savingPolicyBtn: string;
    savedSuccess: string;
    validatorTitle: string;
    validatorDesc: string;
    testQueryPlaceholder: string;
    testQueryBtn: string;
    queryPermitted: string;
    queryBlocked: string;
  };
  memory: {
    subsystem: string;
    title: string;
    description: string;
    projects: string;
    addProject: string;
    forget: string;
    forgetConfirm: string;
    noProjects: string;
    selectProject: string;
    missing: string;
    statObservations: string;
    statDeleted: string;
    statSessions: string;
    statOpenSessions: string;
    statPending: string;
    statPrompts: string;
    viewObservations: string;
    viewSessions: string;
    viewRelations: string;
    searchPlaceholder: string;
    allTypes: string;
    allScopes: string;
    includeDeleted: string;
    newMemory: string;
    refresh: string;
    noObservations: string;
    colType: string;
    colTitle: string;
    colTopicKey: string;
    colRevisions: string;
    colUpdated: string;
    colScope: string;
    pinned: string;
    deleted: string;
    detailTitle: string;
    detailContent: string;
    detailVersions: string;
    detailRelations: string;
    noVersions: string;
    noRelations: string;
    version: string;
    duplicates: string;
    created: string;
    lastSeen: string;
    session: string;
    edit: string;
    pin: string;
    unpin: string;
    softDelete: string;
    restore: string;
    hardDelete: string;
    hardDeleteConfirm: string;
    softDeleteConfirm: string;
    formNewTitle: string;
    formEditTitle: string;
    fieldType: string;
    fieldTitle: string;
    fieldTopicKey: string;
    fieldScope: string;
    scopeProject: string;
    scopePersonal: string;
    fieldContent: string;
    saveBtn: string;
    savingBtn: string;
    cancelBtn: string;
    closeBtn: string;
    saveResultCreated: string;
    saveResultUpdated: string;
    saveResultDeduplicated: string;
    candidatesTitle: string;
    candidatesIncomplete: string;
    sessionsEmpty: string;
    colSessionId: string;
    colStarted: string;
    colEnded: string;
    colObs: string;
    colSummary: string;
    open: string;
    relationsPending: string;
    relationsAll: string;
    relationsEmpty: string;
    judge: string;
    judgeRelation: string;
    judgeReasoning: string;
    judgeApply: string;
    colSource: string;
    colTarget: string;
    colRelation: string;
    colStatus: string;
  };
  hardening: {
    subsystem: string;
    title: string;
    description: string;
    workspaces: string;
    newWorkspace: string;
    editWorkspace: string;
    noWorkspaces: string;
    wsName: string;
    wsDescription: string;
    wsRoots: string;
    wsAddRoot: string;
    wsRootPlaceholder: string;
    wsBrowse: string;
    wsRemoveRoot: string;
    wsDeleteConfirm: string;
    rules: string;
    newRule: string;
    editRule: string;
    noRules: string;
    filterScope: string;
    filterWorkspace: string;
    filterQuery: string;
    filterDisabled: string;
    colSeverity: string;
    colTitle: string;
    colScope: string;
    colCategory: string;
    colKey: string;
    colPriority: string;
    colEnabled: string;
    ruleScope: string;
    ruleWorkspace: string;
    ruleSelectWorkspace: string;
    preCommitTitle: string;
    preCommitDescription: string;
    preCommitAvailable: string;
    preCommitManaged: string;
    preCommitInactive: string;
    preCommitExternal: string;
    preCommitManual: string;
    preCommitInstall: string;
    preCommitRemove: string;
    ruleCheckMode: string;
    ruleCheckPromptOnly: string;
    ruleCheckEnforced: string;
    ruleCheckPath: string;
    ruleCheckDiff: string;
    ruleCheckCommand: string;
    ruleCheckArgv: string;
    ruleCheckGlob: string;
    ruleCheckApproval: string;
    ruleCheckInvalidArgv: string;
    rulePath: string;
    ruleTitle: string;
    ruleKey: string;
    ruleCategory: string;
    ruleSeverity: string;
    rulePriority: string;
    ruleTags: string;
    ruleEnabled: string;
    ruleContent: string;
    scopeGlobal: string;
    scopeWorkspace: string;
    scopePath: string;
    preview: string;
    previewDesc: string;
    previewPick: string;
    previewRun: string;
    previewPathPlaceholder: string;
    previewWorkspaces: string;
    previewRules: string;
    previewNone: string;
    previewOverrides: string;
    exportBtn: string;
    importBtn: string;
    importMerge: string;
    importReplace: string;
    importTitle: string;
    importDesc: string;
    importReplaceWarn: string;
    exported: string;
    imported: string;
    importedWorkspaces: string;
    importedRules: string;
    saveBtn: string;
    savingBtn: string;
    cancelBtn: string;
    deleteBtn: string;
    editBtn: string;
    deleteRuleConfirm: string;
  };
  audit: {
    subsystem: string;
    title: string;
    description: string;
    allowedCount: (count: number) => string;
    blockedCount: (count: number) => string;
    clearLogsBtn: string;
    confirmClear: string;
    filterLabel: string;
    filterAll: (count: number) => string;
    filterAllowed: (count: number) => string;
    filterBlocked: (count: number) => string;
    searchPlaceholder: string;
    colTime: string;
    colStatus: string;
    colTool: string;
    colClient: string;
    colLatency: string;
    colQuery: string;
    emptyLogs: string;
    statusAllowed: string;
    statusBlocked: string;
    drawerTitle: string;
    drawerTimestamp: string;
    drawerTool: string;
    drawerClient: string;
    drawerExecutionTime: string;
    drawerReason: string;
    drawerSqlPayload: string;
    drawerMcpParams: string;
    colTarget: string;
    verifyBtn: string;
    verifyOk: (entries: number, sessions: number) => string;
    verifyFail: (problems: number) => string;
    drawerExit: string;
    drawerHash: string;
    drawerOutput: string;
    drawerTarget: string;
    persistedAt: string;
  };
  mcpModal: {
    title: string;
    telemetryTitle: string;
    statusActive: string;
    statusOffline: string;
    httpSsePortLabel: string;
    restartBtn: string;
    restartingBtn: string;
    quickTab: string;
    vscodeTab: string;
    intellijTab: string;
    claudeTab: string;
    tab1ClickTitle: string;
    tab1ClickDesc: string;
    installClaudeBtn: string;
    installVSCodeBtn: string;
    installVSCodeCommandBtn: string;
    inspectionMode: string;
    installVSCodeSseBtn: string;
    vscodeModeCommand: string;
    vscodeModeSse: string;
    installCursorBtn: string;
    manualEndpointsTitle: string;
    sseEndpointLabel: string;
    httpEndpointLabel: string;
    cliStdioTitle: string;
    vscodeGuideTitle: string;
    vscodeGuideStep1: string;
    vscodeGuideStep2: string;
    intellijGuideTitle: string;
    intellijGuideDesc: string;
    intellijStep1: string;
    intellijStep2: string;
    intellijStep3: string;
    claudeGuideTitle: string;
    claudeGuideDesc: string;
  };
  ssh: {
    subsystem: string;
    title: string;
    description: string;
    newBtn: string;
    emptyTitle: string;
    emptyDesc: string;
    mcpAccess: string;
    mcpOn: string;
    mcpOff: string;
    hostKey: string;
    hostKeyTrusted: string;
    hostKeyMissing: string;
    auth: string;
    authPassword: string;
    authKey: string;
    mode: string;
    modeReadOnly: string;
    modeAllowlist: string;
    modeFull: string;
    testBtn: string;
    testing: string;
    trustBtn: string;
    trustConfirm: (fp: string, keyFile: string) => string;
    mismatchWarning: string;
    verifyHostKeyHint: string;
    connectedTrusted: string;
    knownHostsMatch: string;
    knownHostsNoMatch: string;
    confirmDelete: string;
    confirmFull: string;
    modalNew: string;
    modalEdit: string;
    name: string;
    host: string;
    port: string;
    username: string;
    descriptionLabel: string;
    descriptionHint: string;
    password: string;
    passwordStored: string;
    privateKey: string;
    loadKeyFile: string;
    pasteKey: string;
    keyStored: (name: string) => string;
    passphrase: string;
    passphraseStored: string;
    clearPassphrase: string;
    keyHint: string;
    policyTitle: string;
    modeReadOnlyDesc: string;
    modeAllowlistDesc: string;
    modeFullDesc: string;
    allowedCommands: string;
    allowedCommandsHint: string;
    deniedPatterns: string;
    deniedPatternsHint: string;
    allowFileRead: string;
    timeout: string;
    maxOutput: string;
    rate: string;
    requiredError: string;
    saving: string;
    securityNote: string;
  };
  clients: {
    title: string;
    desc: string;
    detected: string;
    notDetected: string;
    configured: string;
    configureBtn: string;
    reconfigureBtn: string;
    workspaceBtn: string;
    transport: string;
    transportStdio: string;
    transportHttp: string;
    noSsh: string;
    tokenTitle: string;
    tokenDesc: string;
    showToken: string;
    hideToken: string;
    rotateToken: string;
    confirmRotate: string;
    launchCommand: string;
    restartClientHint: string;
  };
  languageModal: {
    title: string;
    description: string;
    englishTitle: string;
    englishDesc: string;
    spanishTitle: string;
    spanishDesc: string;
    activeBadge: string;
    autoDetectNotice: string;
    closeBtn: string;
  };
}

export const translations: Record<Language, Translations> = {
  en: {
    shell: shellEn,
    code: codeEn,
    common: {
      oracleAiBridge: 'ORACLE AI BRIDGE',
      cancel: 'CANCEL',
      save: 'SAVE',
      delete: 'DELETE',
      edit: 'EDIT',
      test: 'TEST',
      active: 'ACTIVE',
      error: 'ERROR',
      success: 'SUCCESS',
      loading: 'LOADING...',
      clear: 'CLEAR',
      copy: 'COPY',
      copied: 'COPIED',
      keychainError: 'The operating system vault could not store or read the secret. Unlock your keychain (macOS Keychain or Windows Credential Manager) and allow access when the system asks, then try again.',
      close: 'CLOSE',
      all: 'ALL',
    },
    header: {
      navConnections: 'CONNECTIONS',
      navQueries: 'QUERIES & PL/SQL',
      navSecurity: 'MCP PERMISSIONS',
      navAudit: 'AUDIT',
      navSsh: 'SSH',
      navMemory: 'MEMORY',
      navHardening: 'HARDENING',
      dbTarget: 'DB',
      noDbTarget: 'NO DB ACTIVE',
      mcpOnline: 'MCP: ONLINE',
      mcpOffline: 'MCP: OFFLINE',
      mcpConfigBtn: 'CONFIG MCP',
      secReadOnly: 'READ-ONLY (SELECT)',
      secPermissive: 'PERMISSIVE',
    },
    connections: {
      subsystem: '// SUB-SYSTEM: DATABASE_HUB',
      configuredCount: (count) => `[${count} CONNECTIONS CONFIGURED]`,
      title: 'ORACLE CONNECTION MANAGEMENT',
      description: 'Configure database endpoints used by the MCP bridge and the SQL studio.',
      newConnectionBtn: 'NEW CONNECTION',
      noConnectionsTitle: 'NO REGISTERED CONNECTIONS',
      noConnectionsDesc: 'Add a connection to your Oracle database (11g, 12c, 19c, 21c or 23ai) to enable MCP AI agents to inspect schemas and run queries.',
      setupFirstBtn: 'CONFIGURE FIRST CONNECTION',
      activeInMcp: 'ACTIVE IN MCP',
      activateBtn: '[ ACTIVATE ]',
      activateTooltip: 'Set as active connection for MCP agents',
      hostPort: 'HOST:PORT:',
      user: 'USER:',
      encryption: 'ENCRYPTION:',
      testBtn: 'TEST',
      testing: 'TESTING...',
      testOk: '● TEST OK',
      testError: '✕ ERROR',
      editTooltip: 'Edit connection profile',
      deleteTooltip: 'Delete connection profile',
      confirmDelete: 'Are you sure you want to delete this Oracle connection profile?',
    },
    modal: {
      newTitle: '// NEW_ORACLE_CONNECTION',
      editTitle: '// EDIT_ORACLE_PROFILE',
      nameLabel: 'CONNECTION NAME *',
      namePlaceholder: 'e.g. Production Oracle 19c',
      hostLabel: 'HOST / IP *',
      portLabel: 'PORT *',
      idTypeLabel: 'IDENTIFIER TYPE',
      serviceNameOption: 'Service Name',
      sidOption: 'SID (Legacy)',
      serviceNameLabel: 'SERVICE NAME *',
      sidLabel: 'SID *',
      usernameLabel: 'USERNAME *',
      passwordLabel: 'PASSWORD (VAULTED SECURELY IN OS)',
      passwordVaultNotice: 'Secrets are vaulted natively in macOS Keychain or Windows Credential Manager. Never saved in plaintext.',
      sslLabel: 'ENCRYPTION SSL / TCPS',
      walletLabel: 'ORACLE WALLET DIRECTORY (OPTIONAL FOR CLOUD / TCPS)',
      walletPlaceholder: '/path/to/wallet/dir or C:\\wallet',
      walletNotice: 'Specify directory containing cwallet.sso if connecting to Oracle Autonomous Cloud DB.',
      requiredFieldsError: 'Please complete all required fields (*).',
      hostUserRequiredError: 'Host and Username are required to test connection.',
      testBtn: 'TEST CONNECTION',
      testingBtn: 'TESTING...',
      saveBtn: 'SAVE PROFILE',
      savingBtn: 'SAVING...',
      tnsSectionTitle: 'IMPORT FROM TNSNAMES.ORA',
      tnsImportBtn: 'BROWSE TNSNAMES.ORA...',
      tnsDetectedLabel: 'DETECTED IN SYSTEM:',
      tnsSelectAliasPlaceholder: 'SELECT TNS ALIAS TO POPULATE FORM...',
      tnsAliasesLoaded: (count) => `[${count} ALIASES LOADED]`,
      tnsNotice: 'Parses Host, Port, Service Name / SID, and TCPS protocol directly into the form.',
      dbeaverSectionTitle: 'IMPORT FROM DBEAVER',
      dbeaverImportBtn: 'BROWSE DATA-SOURCES.JSON...',
      dbeaverDetectedLabel: 'DETECTED DBEAVER WORKSPACE:',
      dbeaverSelectConnPlaceholder: 'SELECT ORACLE CONNECTION FROM DBEAVER...',
      dbeaverConnsLoaded: (count) => `[${count} ORACLE CONNECTIONS FOUND]`,
      dbeaverNotice: 'Imports Host, Port, Service/SID, and Username directly from DBeaver data sources.',
      importToggleLabel: 'IMPORT PROFILE FROM:',
      importTabTns: 'TNSNAMES.ORA',
      importTabDbeaver: 'DBEAVER',
    },
    queryStudio: {
      subsystem: '// SUB-SYSTEM: SQL_STUDIO',
      title: 'SQL & PL/SQL EXECUTION ENGINE',
      description: 'Inspect schemas, run queries, and execute PL/SQL blocks capturing real-time DBMS_OUTPUT.',
      schemaTitle: 'OBJECT EXPLORER',
      searchSchemaPlaceholder: 'Filter tables, views...',
      loadingSchema: 'Loading schema...',
      emptySchema: 'No schema objects found or no active connection.',
      tablesHeader: 'TABLES',
      viewsHeader: 'VIEWS',
      proceduresHeader: 'PROCEDURES',
      tabSql: 'SQL QUERY (DATA GRID)',
      tabPlsql: 'PL/SQL RUNNER (DBMS_OUTPUT)',
      runSqlBtn: 'EXECUTE SQL',
      runPlsqlBtn: 'EXECUTE PL/SQL',
      runningBtn: 'RUNNING...',
      exportCsvBtn: 'EXPORT CSV',
      noActiveDb: 'No active Oracle connection selected.',
      executionTelemetry: (rows, ms) => `${rows} rows retrieved in ${ms}ms`,
      plsqlSuccess: (ms) => `Block executed successfully in ${ms}ms`,
      plsqlConsoleTitle: 'DBMS_OUTPUT CONSOLE',
      clearConsole: 'CLEAR CONSOLE',
      noDbmsOutput: 'No DBMS_OUTPUT captured for this execution.',
      tableColumnsTitle: (table) => `SCHEMA // ${table}`,
      colName: 'COLUMN',
      colType: 'TYPE',
      colNullable: 'NULLABLE',
      colPk: 'PK',
      emptyResults: 'Execute a SQL query above to see data grid results.',
      openScriptBtn: 'OPEN .SQL SCRIPT...',
      saveScriptBtn: 'SAVE SCRIPT',
      saveAsScriptBtn: 'SAVE AS...',
      runCurrentBtn: 'EXECUTE',
      runSelectionBtn: 'EXECUTE SELECTION',
      runStepBtn: 'STEP & NEXT',
      runScriptBtn: 'RUN SCRIPT',
      statementCounter: (curr, total) => `STMT ${curr} OF ${total}`,
      scriptResultsTitle: 'SCRIPT EXECUTION RESULTS',
      noFileLoaded: 'UNSAVED BUFFER',
      cursorPos: (line, col) => `Ln ${line}, Col ${col}`,
      statementsDetected: (count) => `${count} statement${count === 1 ? '' : 's'}`,
      clearBuffer: 'CLEAR',
      shortcutHint: '⌘↵ Run • ⌘⇧↵ All',
    },
    security: {
      subsystem: '// SUB-SYSTEM: MCP_FIREWALL',
      title: 'MCP SECURITY POLICIES & PERMISSIONS',
      description: 'Guard rails enforcing strict database protections against unintended or destructive AI modifications.',
      policyModeTitle: 'FIREWALL OPERATION MODE',
      policyModeDesc: 'Controls whether AI agents can only perform queries or modify data.',
      modeReadOnly: 'STRICT READ-ONLY (SELECT ONLY)',
      modeReadOnlyDesc: 'Permits SELECT only. Automatically rejects INSERT, UPDATE, DELETE, DROP, ALTER, and any DDL.',
      modePermissive: 'PERMISSIVE (MODIFICATIONS ALLOWED)',
      modePermissiveDesc: 'Allows write operations, except specifically blocked keywords configured below.',
      plsqlSwitchTitle: 'ALLOW PL/SQL BLOCK EXECUTION',
      plsqlSwitchDesc: 'Enables AI agents to call oracle_execute_plsql for stored packages and anonymous blocks.',
      plsqlEnabled: 'PL/SQL ENABLED',
      plsqlDisabled: 'PL/SQL BLOCKED',
      maxRowsTitle: 'MAX ROWS RETRIEVABLE PER MCP QUERY',
      maxRowsDesc: 'Protects database performance and model context limit by capping result sets.',
      blockedKeywordsTitle: 'BLOCKED SQL KEYWORDS',
      blockedKeywordsDesc: 'Queries containing any of these keywords will be blocked by the MCP parser.',
      addKeywordPlaceholder: 'e.g. TRUNCATE',
      addBtn: 'ADD',
      resetDefaultsBtn: 'RESTORE DEFAULTS',
      savePolicyBtn: 'SAVE SECURITY POLICY',
      savingPolicyBtn: 'SAVING...',
      savedSuccess: 'POLICY APPLIED SUCCESSFULLY',
      validatorTitle: 'LIVE PARSER & VALIDATOR TEST',
      validatorDesc: 'Test how your security policy evaluates incoming SQL queries.',
      testQueryPlaceholder: 'Enter a SQL query to test...',
      testQueryBtn: 'EVALUATE QUERY',
      queryPermitted: 'ALLOWED BY POLICY',
      queryBlocked: 'BLOCKED BY POLICY',
    },
    memory: {
      subsystem: "PROJECT MEMORY SUBSYSTEM",
      title: "PROJECT MEMORY",
      description: "Per-project knowledge base shared across agent sessions (.dbridge/memory.db).",
      projects: "PROJECTS",
      addProject: "ADD PROJECT FOLDER",
      forget: "FORGET",
      forgetConfirm: "Remove this project from the list? The memory database is NOT deleted.",
      noProjects: "No projects registered yet. Add a project folder to start.",
      selectProject: "Select a project to inspect its memory.",
      missing: "MISSING",
      statObservations: "OBSERVATIONS",
      statDeleted: "DELETED",
      statSessions: "SESSIONS",
      statOpenSessions: "OPEN SESSIONS",
      statPending: "PENDING RELATIONS",
      statPrompts: "PROMPTS",
      viewObservations: "OBSERVATIONS",
      viewSessions: "SESSIONS",
      viewRelations: "RELATIONS",
      searchPlaceholder: "Search memory...",
      allTypes: "ALL TYPES",
      allScopes: "ALL SCOPES",
      includeDeleted: "Include deleted",
      newMemory: "NEW MEMORY",
      refresh: "REFRESH",
      noObservations: "No observations found.",
      colType: "TYPE",
      colTitle: "TITLE",
      colTopicKey: "TOPIC KEY",
      colRevisions: "REV",
      colUpdated: "UPDATED",
      colScope: "SCOPE",
      pinned: "PINNED",
      deleted: "DELETED",
      detailTitle: "OBSERVATION",
      detailContent: "CONTENT",
      detailVersions: "VERSION HISTORY",
      detailRelations: "RELATIONS",
      noVersions: "No previous versions.",
      noRelations: "No relations.",
      version: "Version",
      duplicates: "Duplicates",
      created: "Created",
      lastSeen: "Last seen",
      session: "Session",
      edit: "EDIT",
      pin: "PIN",
      unpin: "UNPIN",
      softDelete: "DELETE",
      restore: "RESTORE",
      hardDelete: "DELETE PERMANENTLY",
      hardDeleteConfirm: "Permanently delete this observation? This cannot be undone.",
      softDeleteConfirm: "Move this observation to deleted?",
      formNewTitle: "NEW MEMORY",
      formEditTitle: "EDIT MEMORY",
      fieldType: "Type",
      fieldTitle: "Title",
      fieldTopicKey: "Topic key (optional, upserts)",
      fieldScope: "Scope",
      scopeProject: "project",
      scopePersonal: "personal",
      fieldContent: "Content",
      saveBtn: "SAVE",
      savingBtn: "SAVING...",
      cancelBtn: "CANCEL",
      closeBtn: "CLOSE",
      saveResultCreated: "Memory created.",
      saveResultUpdated: "Memory updated (topic key upsert).",
      saveResultDeduplicated: "Duplicate detected; existing memory refreshed.",
      candidatesTitle: "POSSIBLE CONFLICTS",
      candidatesIncomplete: "Conflict detection was incomplete.",
      sessionsEmpty: "No sessions recorded.",
      colSessionId: "SESSION",
      colStarted: "STARTED",
      colEnded: "ENDED",
      colObs: "OBS",
      colSummary: "SUMMARY",
      open: "OPEN",
      relationsPending: "PENDING",
      relationsAll: "ALL",
      relationsEmpty: "No relations.",
      judge: "JUDGE",
      judgeRelation: "Relation",
      judgeReasoning: "Reasoning",
      judgeApply: "APPLY JUDGMENT",
      colSource: "SOURCE",
      colTarget: "TARGET",
      colRelation: "RELATION",
      colStatus: "STATUS",
    },
    hardening: {
      subsystem: "HARDENING RULES REPOSITORY",
      title: "HARDENING",
      description: "Baseline rules agents must follow: global, per workspace, or per folder. Managed here, read-only for agents.",
      workspaces: "WORKSPACES",
      newWorkspace: "NEW WORKSPACE",
      editWorkspace: "EDIT WORKSPACE",
      noWorkspaces: "No workspaces defined.",
      wsName: "Name",
      wsDescription: "Description",
      wsRoots: "Root folders",
      wsAddRoot: "Add root",
      wsRootPlaceholder: "/absolute/path",
      wsBrowse: "BROWSE",
      wsRemoveRoot: "Remove",
      wsDeleteConfirm: "Delete this workspace? All of its rules will be deleted too.",
      rules: "RULES",
      newRule: "NEW RULE",
      editRule: "EDIT RULE",
      noRules: "No rules found.",
      filterScope: "ALL SCOPES",
      filterWorkspace: "ALL WORKSPACES",
      filterQuery: "Search rules...",
      filterDisabled: "Include disabled",
      colSeverity: "SEVERITY",
      colTitle: "TITLE",
      colScope: "SCOPE / SOURCE",
      colCategory: "CATEGORY",
      colKey: "KEY",
      colPriority: "PRIORITY",
      colEnabled: "ENABLED",
      ruleScope: "Scope",
      ruleWorkspace: "Workspace",
      ruleSelectWorkspace: "Select workspace...",
      preCommitTitle: "Git pre-commit",
      preCommitDescription: "Install an optional check for staged changes. DBridge never changes an existing hook.",
      preCommitAvailable: "Not installed",
      preCommitManaged: "Managed by DBridge",
      preCommitInactive: "Inactive: Git requires an executable hook",
      preCommitExternal: "Existing hook — manual integration",
      preCommitManual: "Manual integration required",
      preCommitInstall: "Install pre-commit",
      preCommitRemove: "Remove pre-commit",
      ruleCheckMode: "Enforcement",
      ruleCheckPromptOnly: "Prompt only",
      ruleCheckEnforced: "Check configured",
      ruleCheckPath: "Forbidden path",
      ruleCheckDiff: "Forbidden added text",
      ruleCheckCommand: "Command",
      ruleCheckArgv: "Arguments (JSON array)",
      ruleCheckGlob: "Repository-relative glob",
      ruleCheckApproval: "Saving does not authorize execution. Each repository requires local approval.",
      ruleCheckInvalidArgv: "Enter a JSON array of strings starting with the executable.",
      rulePath: "Folder path",
      ruleTitle: "Title",
      ruleKey: "Key (same key overrides less specific rules)",
      ruleCategory: "Category",
      ruleSeverity: "Severity",
      rulePriority: "Priority",
      ruleTags: "Tags (comma-separated)",
      ruleEnabled: "Enabled",
      ruleContent: "Content",
      scopeGlobal: "global",
      scopeWorkspace: "workspace",
      scopePath: "path",
      preview: "EFFECTIVE PREVIEW",
      previewDesc: "Pick a folder to see the ordered rules an agent would receive.",
      previewPick: "PICK FOLDER",
      previewRun: "PREVIEW",
      previewPathPlaceholder: "/absolute/path/to/folder",
      previewWorkspaces: "MATCHED WORKSPACES",
      previewRules: "RESULTING RULES",
      previewNone: "No rules apply to this folder.",
      previewOverrides: "overrides",
      exportBtn: "EXPORT",
      importBtn: "IMPORT",
      importMerge: "MERGE",
      importReplace: "REPLACE",
      importTitle: "IMPORT RULES",
      importDesc: "Choose how to apply the imported file.",
      importReplaceWarn: "Replace removes all existing workspaces and rules first.",
      exported: "Exported to",
      imported: "Imported",
      importedWorkspaces: "workspaces",
      importedRules: "rules",
      saveBtn: "SAVE",
      savingBtn: "SAVING...",
      cancelBtn: "CANCEL",
      deleteBtn: "DELETE",
      editBtn: "EDIT",
      deleteRuleConfirm: "Delete this rule?",
    },
    audit: {
      subsystem: '// TELEMETRY: AUDIT_TRAIL',
      title: 'LIVE MCP AUDIT LOG (STREAM)',
      description: 'Inspect every tool call and database query initiated by connected AI agents.',
      allowedCount: (count) => `ALLOWED: ${count}`,
      blockedCount: (count) => `BLOCKED: ${count}`,
      clearLogsBtn: 'CLEAR AUDIT LOGS',
      confirmClear: 'Clear all audit logs?',
      filterLabel: 'FILTER:',
      filterAll: (count) => `ALL (${count})`,
      filterAllowed: (count) => `ALLOWED (${count})`,
      filterBlocked: (count) => `BLOCKED (${count})`,
      searchPlaceholder: 'Search queries, tools, or clients...',
      colTime: 'TIMESTAMP',
      colStatus: 'STATUS',
      colTool: 'TOOL',
      colClient: 'CLIENT',
      colLatency: 'LATENCY',
      colQuery: 'QUERY / INTENT',
      emptyLogs: 'No audit logs recorded yet. MCP calls will appear here in real time.',
      statusAllowed: 'ALLOWED',
      statusBlocked: 'BLOCKED',
      drawerTitle: 'AUDIT EVENT DETAIL',
      drawerTimestamp: 'TIMESTAMP:',
      drawerTool: 'MCP TOOL:',
      drawerClient: 'CLIENT / AGENT:',
      drawerExecutionTime: 'EXECUTION TIME:',
      drawerReason: 'SECURITY REASON / BLOCK INFO:',
      drawerSqlPayload: 'SQL / PAYLOAD:',
      drawerMcpParams: 'FULL MCP PARAMETERS:',
      colTarget: 'TARGET',
      verifyBtn: 'VERIFY INTEGRITY',
      verifyOk: (e, s) => `✓ Hash chains intact: ${e} entries in ${s} sessions`,
      verifyFail: (n) => `✕ ${n} integrity problem(s) found`,
      drawerExit: 'EXIT CODE:',
      drawerHash: 'CHAIN HASH:',
      drawerOutput: 'OUTPUT:',
      drawerTarget: 'TARGET:',
      persistedAt: 'Append-only log:',
    },
    mcpModal: {
      title: '// MCP_SERVER_CONFIGURATION',
      telemetryTitle: 'STATUS // TELEMETRY',
      statusActive: 'LISTENING & HEALTHY',
      statusOffline: 'STOPPED',
      httpSsePortLabel: 'HTTP / SSE LISTENER PORT',
      restartBtn: 'APPLY & RESTART',
      restartingBtn: 'RESTARTING...',
      quickTab: '1-CLICK INSTALL',
      vscodeTab: 'VS CODE / COPILOT',
      intellijTab: 'INTELLIJ IDEA',
      claudeTab: 'CLAUDE DESKTOP',
      tab1ClickTitle: 'ASSISTED 1-CLICK INTEGRATIONS',
      tab1ClickDesc: `Click a button below to automatically register ${__APP_NAME__} in your AI coding assistant configuration.`,
      installClaudeBtn: 'CONFIGURE CLAUDE DESKTOP',
      installVSCodeBtn: 'CONFIGURE VS CODE',
      installVSCodeCommandBtn: 'CONFIGURE VS CODE (COMMAND / STDIO)',
      inspectionMode: 'Inspection: pin the active connection at startup; disable PL/SQL and switching.',
      installVSCodeSseBtn: 'CONFIGURE VS CODE (SSE / URL)',
      vscodeModeCommand: 'CLI COMMAND MODE (STDIO - RECOMMENDED FOR COPILOT / IN PATH)',
      vscodeModeSse: 'HTTP MODE · 127.0.0.1 + BEARER TOKEN (REQUIRES RUNNING DBRIDGE APP)',
      installCursorBtn: 'CONFIGURE CURSOR (~/.cursor/mcp.json)',
      manualEndpointsTitle: 'ACTIVE NETWORK ENDPOINTS',
      sseEndpointLabel: 'SSE PROTOCOL URL:',
      httpEndpointLabel: 'DIRECT HTTP/JSON-RPC URL:',
      cliStdioTitle: 'CLI STDIO RUNNER COMMAND',
      vscodeGuideTitle: 'VS CODE & GITHUB COPILOT MCP SETUP',
      vscodeGuideStep1: `1. VS Code (Copilot agent mode) launches ${__APP_NAME__} over STDIO from the user or workspace mcp.json. Use the discovery list above, or paste one of the snippets below.`,
      vscodeGuideStep2: `2. Open Copilot Chat in Agent mode → Tools: the ${__APP_NAME__} Oracle and SSH tools appear. HTTP needs the bearer token header.`,
      intellijGuideTitle: 'INTELLIJ IDEA / JETBRAINS SETUP (WINDOWS & MACOS)',
      intellijGuideDesc: `Configure ${__APP_NAME__} in IntelliJ IDEA via the Model Context Protocol settings:`,
      intellijStep1: '1. Copilot for JetBrains and Junie are configured automatically from the discovery list above.',
      intellijStep2: '2. For JetBrains AI Assistant: Settings → Tools → AI Assistant → Model Context Protocol (MCP) → Add → Command (STDIO).',
      intellijStep3: `3. Name it "${__APP_MCP__}" and paste this JSON (or the command and arguments):`,
      claudeGuideTitle: 'CLAUDE DESKTOP SETUP',
      claudeGuideDesc: 'Claude Desktop loads servers from ~/Library/Application Support/Claude/claude_desktop_config.json on macOS, or %APPDATA%\\Claude\\claude_desktop_config.json on Windows.',
    },
    ssh: {
      subsystem: 'SUBSYSTEM // SSH_BRIDGE',
      title: 'SSH HOSTS',
      description: `Remote machines MCP agents may operate on. ${__APP_NAME__} keeps credentials in the OS keychain, pins host keys and enforces a per-host command policy.`,
      newBtn: 'NEW SSH HOST',
      emptyTitle: 'NO SSH HOSTS',
      emptyDesc: 'Add a machine with a password or private key (OpenSSH, PEM or PuTTY .ppk). Agents never see the credentials.',
      mcpAccess: 'MCP ACCESS',
      mcpOn: 'EXPOSED TO MCP',
      mcpOff: 'HIDDEN FROM MCP',
      hostKey: 'HOST KEY',
      hostKeyTrusted: 'PINNED',
      hostKeyMissing: 'NOT TRUSTED — TEST TO VERIFY',
      auth: 'AUTH',
      authPassword: 'PASSWORD',
      authKey: 'PRIVATE KEY',
      mode: 'POLICY',
      modeReadOnly: 'READ-ONLY',
      modeAllowlist: 'ALLOWLIST',
      modeFull: 'FULL',
      testBtn: 'TEST',
      testing: 'TESTING...',
      trustBtn: 'TRUST THIS FINGERPRINT',
      trustConfirm: (fp, keyFile) => `Only trust this key if it matches the server's real fingerprint (e.g. ssh-keygen -lf ${keyFile} on the server):\n\n${fp}\n\nTrust it?`,
      verifyHostKeyHint: 'Host reachable. Verify this fingerprint out of band and trust it before credentials are sent.',
      connectedTrusted: 'Connected and authenticated; the host key matches the pinned fingerprint.',
      mismatchWarning: 'HOST KEY CHANGED. The server presented a different key than the pinned one. Do not trust it unless the server was legitimately reinstalled.',
      knownHostsMatch: 'Matches ~/.ssh/known_hosts',
      knownHostsNoMatch: 'Not in ~/.ssh/known_hosts',
      confirmDelete: 'Delete this SSH host and purge its credentials from the OS keychain?',
      confirmFull: 'FULL mode lets agents run any command (pipes, sudo, writes) except denied patterns. Use a least-privilege account. Continue?',
      modalNew: '// NEW_SSH_HOST',
      modalEdit: '// EDIT_SSH_HOST',
      name: 'NAME',
      host: 'HOST',
      port: 'PORT',
      username: 'USERNAME',
      descriptionLabel: 'PURPOSE (shown to agents)',
      descriptionHint: 'e.g. Staging web server – nginx + app logs',
      password: 'PASSWORD',
      passwordStored: '•••••••• stored in keychain (leave blank to keep)',
      privateKey: 'PRIVATE KEY',
      loadKeyFile: 'LOAD KEY FILE',
      pasteKey: 'or paste the key (OpenSSH / PEM / PuTTY .ppk)',
      keyStored: (name) => `Key stored in keychain: ${name}`,
      passphrase: 'KEY PASSPHRASE',
      passphraseStored: '•••••••• stored (leave blank to keep)',
      clearPassphrase: 'remove stored passphrase',
      keyHint: `The key file is read by ${__APP_NAME__} and stored in the OS keychain; you can delete the original afterwards.`,
      policyTitle: 'AGENT COMMAND POLICY',
      modeReadOnlyDesc: 'Curated inspection commands (ls, cat, df, ps, systemctl status, journalctl…). No pipes, redirection or expansion. Secret files refused.',
      modeAllowlistDesc: 'Only the command prefixes you list below. No shell syntax.',
      modeFullDesc: 'Any command, including pipes and writes. Denied patterns still apply.',
      allowedCommands: 'ALLOWED COMMAND PREFIXES (one per line)',
      allowedCommandsHint: 'systemctl restart myapp\ndocker compose -f /srv/app.yml ps',
      deniedPatterns: 'DENIED PATTERNS (regex, one per line, all modes)',
      deniedPatternsHint: 'Case-insensitive regular expressions',
      allowFileRead: 'Allow ssh_read_file',
      timeout: 'TIMEOUT (s)',
      maxOutput: 'MAX OUTPUT (KB)',
      rate: 'CMDS / MIN',
      requiredError: 'Name, host and username are required.',
      saving: 'SAVING...',
      securityNote: `Use a dedicated least-privilege account. Policies limit what ${__APP_NAME__} forwards; the remote OS permissions are the final boundary.`,
    },
    clients: {
      title: 'IDE & AGENT DISCOVERY',
      desc: `Register ${__APP_NAME__} in the MCP clients installed on this machine. They will discover every tool (Oracle + SSH) on their next start.`,
      detected: 'DETECTED',
      notDetected: 'NOT FOUND',
      configured: 'CONFIGURED',
      configureBtn: 'CONFIGURE',
      reconfigureBtn: 'UPDATE',
      workspaceBtn: 'CHOOSE FOLDER & CONFIGURE',
      transport: 'TRANSPORT',
      transportStdio: 'STDIO (recommended, no network)',
      transportHttp: 'HTTP + token (127.0.0.1)',
      noSsh: 'Hide SSH tools (--no-ssh)',
      tokenTitle: 'HTTP BEARER TOKEN',
      tokenDesc: 'The HTTP transport listens on 127.0.0.1 only and requires this token. Rotate it if it leaks.',
      showToken: 'SHOW',
      hideToken: 'HIDE',
      rotateToken: 'ROTATE',
      confirmRotate: 'Rotating breaks every HTTP client until it is reconfigured. Continue?',
      launchCommand: 'STDIO LAUNCH COMMAND',
      restartClientHint: 'Restart or reload the client (VS Code: “MCP: List Servers” → Restart) to pick up changes.',
    },
    languageModal: {
      title: '// INTERFACE_LANGUAGE_SETTINGS',
      description: 'Select your preferred language for the application workspace.',
      englishTitle: 'ENGLISH',
      englishDesc: 'Default workspace language / Telemetry & Controls',
      spanishTitle: 'ESPAÑOL',
      spanishDesc: 'Localización completa en español / Telemetría y Controles',
      activeBadge: 'ACTIVE',
      autoDetectNotice: 'System default locale detected on launch. Choice is persisted locally.',
      closeBtn: 'CLOSE',
    },
  },
  es: {
    shell: shellEs,
    code: codeEs,
    common: {
      oracleAiBridge: 'PUENTE ORACLE PARA IA',
      cancel: 'CANCELAR',
      save: 'GUARDAR',
      delete: 'ELIMINAR',
      edit: 'EDITAR',
      test: 'PROBAR',
      active: 'ACTIVA',
      error: 'ERROR',
      success: 'ÉXITO',
      loading: 'CARGANDO...',
      clear: 'LIMPIAR',
      copy: 'COPIAR',
      copied: 'COPIADO',
      keychainError: 'El almacén seguro del sistema no pudo guardar o leer el secreto. Desbloquea tu llavero (Llavero de macOS o Administrador de credenciales de Windows) y permite el acceso cuando el sistema lo pida; luego inténtalo de nuevo.',
      close: 'CERRAR',
      all: 'TODOS',
    },
    header: {
      navConnections: 'CONEXIONES',
      navQueries: 'CONSULTAS & PL/SQL',
      navSecurity: 'PERMISOS MCP',
      navAudit: 'AUDITORÍA',
      navSsh: 'SSH',
      navMemory: 'MEMORIA',
      navHardening: 'HARDENING',
      dbTarget: 'BD',
      noDbTarget: 'SIN BD ACTIVA',
      mcpOnline: 'MCP: EN LÍNEA',
      mcpOffline: 'MCP: DESCONECTADO',
      mcpConfigBtn: 'CONFIG MCP',
      secReadOnly: 'SOLO LECTURA (SELECT)',
      secPermissive: 'PERMISIVO',
    },
    connections: {
      subsystem: '// SUB-SISTEMA: DATABASE_HUB',
      configuredCount: (count) => `[${count} CONEXIONES CONFIGURADAS]`,
      title: 'GESTIÓN DE CONEXIONES ORACLE',
      description: 'Configura los endpoints de bases de datos que el puente MCP y el explorador SQL utilizarán.',
      newConnectionBtn: 'NUEVA CONEXIÓN',
      noConnectionsTitle: 'NO HAY CONEXIONES REGISTRADAS',
      noConnectionsDesc: 'Agrega una conexión a tu base de datos Oracle (11g, 12c, 19c, 21c o 23ai) para permitir que los agentes MCP consulten esquemas.',
      setupFirstBtn: 'CONFIGURAR PRIMERA CONEXIÓN',
      activeInMcp: 'ACTIVA EN MCP',
      activateBtn: '[ ACTIVAR ]',
      activateTooltip: 'Establecer como conexión activa para MCP',
      hostPort: 'HOST:PUERTO:',
      user: 'USUARIO:',
      encryption: 'ENCRIPTACIÓN:',
      testBtn: 'PROBAR',
      testing: 'PROBANDO...',
      testOk: '● TEST OK',
      testError: '✕ ERROR',
      editTooltip: 'Editar perfil de conexión',
      deleteTooltip: 'Eliminar perfil de conexión',
      confirmDelete: '¿Confirmas que deseas eliminar este perfil de conexión Oracle?',
    },
    modal: {
      newTitle: '// NUEVA_CONEXIÓN_ORACLE',
      editTitle: '// EDITAR_PERFIL_ORACLE',
      nameLabel: 'NOMBRE DE LA CONEXIÓN *',
      namePlaceholder: 'ej. Oracle 19c Producción',
      hostLabel: 'HOST / IP *',
      portLabel: 'PUERTO *',
      idTypeLabel: 'TIPO DE IDENTIFICADOR',
      serviceNameOption: 'Nombre de Servicio',
      sidOption: 'SID (Legacy)',
      serviceNameLabel: 'NOMBRE DE SERVICIO *',
      sidLabel: 'SID *',
      usernameLabel: 'USUARIO *',
      passwordLabel: 'CONTRASEÑA (BÓVEDA SEGURA EN EL SO)',
      passwordVaultNotice: 'Los secretos se guardan de forma nativa en macOS Keychain o Windows Credential Manager. Cero texto plano.',
      sslLabel: 'ENCRIPTACIÓN SSL / TCPS',
      walletLabel: 'DIRECTORIO ORACLE WALLET (OPCIONAL PARA CLOUD / TCPS)',
      walletPlaceholder: '/ruta/al/directorio/wallet o C:\\wallet',
      walletNotice: 'Especifica la carpeta con cwallet.sso si te conectas a Oracle Autonomous Cloud DB.',
      requiredFieldsError: 'Por favor completa todos los campos requeridos (*).',
      hostUserRequiredError: 'Host y Usuario son requeridos para probar la conexión.',
      testBtn: 'PROBAR CONEXIÓN',
      testingBtn: 'PROBANDO...',
      saveBtn: 'GUARDAR PERFIL',
      savingBtn: 'GUARDANDO...',
      tnsSectionTitle: 'IMPORTAR DESDE TNSNAMES.ORA',
      tnsImportBtn: 'BUSCAR TNSNAMES.ORA...',
      tnsDetectedLabel: 'DETECTADOS EN EL SISTEMA:',
      tnsSelectAliasPlaceholder: 'SELECCIONAR ALIAS TNS PARA LLENAR EL FORMULARIO...',
      tnsAliasesLoaded: (count) => `[${count} ALIAS CARGADOS]`,
      tnsNotice: 'Autocompleta Host, Puerto, Service Name / SID y protocolo TCPS en el formulario.',
      dbeaverSectionTitle: 'IMPORTAR DESDE DBEAVER',
      dbeaverImportBtn: 'BUSCAR DATA-SOURCES.JSON...',
      dbeaverDetectedLabel: 'WORKSPACE DE DBEAVER DETECTADO:',
      dbeaverSelectConnPlaceholder: 'SELECCIONAR CONEXIÓN ORACLE DE DBEAVER...',
      dbeaverConnsLoaded: (count) => `[${count} CONEXIONES ORACLE ENCONTRADAS]`,
      dbeaverNotice: 'Importa Host, Puerto, Service/SID y Usuario directamente desde los orígenes de datos de DBeaver.',
      importToggleLabel: 'IMPORTAR PERFIL DESDE:',
      importTabTns: 'TNSNAMES.ORA',
      importTabDbeaver: 'DBEAVER',
    },
    queryStudio: {
      subsystem: '// SUB-SISTEMA: SQL_STUDIO',
      title: 'MOTOR DE CONSULTAS SQL & PL/SQL',
      description: 'Explora esquemas, ejecuta consultas y corre bloques PL/SQL capturando DBMS_OUTPUT en tiempo real.',
      schemaTitle: 'EXPLORADOR DE OBJETOS',
      searchSchemaPlaceholder: 'Filtrar tablas, vistas...',
      loadingSchema: 'Cargando esquema...',
      emptySchema: 'No se encontraron objetos o no hay conexión activa.',
      tablesHeader: 'TABLAS',
      viewsHeader: 'VISTAS',
      proceduresHeader: 'PROCEDIMIENTOS',
      tabSql: 'CONSULTA SQL (DATA GRID)',
      tabPlsql: 'EJECUTOR PL/SQL (DBMS_OUTPUT)',
      runSqlBtn: 'EJECUTAR SQL',
      runPlsqlBtn: 'EJECUTAR PL/SQL',
      runningBtn: 'EJECUTANDO...',
      exportCsvBtn: 'EXPORTAR CSV',
      noActiveDb: 'No hay una conexión Oracle activa seleccionada.',
      executionTelemetry: (rows, ms) => `${rows} filas obtenidas en ${ms}ms`,
      plsqlSuccess: (ms) => `Bloque ejecutado con éxito en ${ms}ms`,
      plsqlConsoleTitle: 'CONSOLA DBMS_OUTPUT',
      clearConsole: 'LIMPIAR CONSOLA',
      noDbmsOutput: 'No se capturó salida DBMS_OUTPUT en esta ejecución.',
      tableColumnsTitle: (table) => `ESQUEMA // ${table}`,
      colName: 'COLUMNA',
      colType: 'TIPO',
      colNullable: 'NULABLE',
      colPk: 'PK',
      emptyResults: 'Ejecuta una consulta SQL para visualizar resultados en la grilla.',
      openScriptBtn: 'ABRIR SCRIPT .SQL...',
      saveScriptBtn: 'GUARDAR SCRIPT',
      saveAsScriptBtn: 'GUARDAR COMO...',
      runCurrentBtn: 'EJECUTAR',
      runSelectionBtn: 'EJECUTAR SELECCIÓN',
      runStepBtn: 'PASO A PASO',
      runScriptBtn: 'TODO EL SCRIPT',
      statementCounter: (curr, total) => `SENTENCIA ${curr} DE ${total}`,
      scriptResultsTitle: 'RESULTADOS DEL SCRIPT',
      noFileLoaded: 'BUFFER SIN GUARDAR',
      cursorPos: (line, col) => `Lín ${line}, Col ${col}`,
      statementsDetected: (count) => `${count} sentencia${count === 1 ? '' : 's'}`,
      clearBuffer: 'LIMPIAR',
      shortcutHint: '⌘↵ Ejecutar • ⌘⇧↵ Todo el script',
    },
    security: {
      subsystem: '// SUB-SISTEMA: MCP_FIREWALL',
      title: 'POLÍTICAS Y PERMISOS DE SEGURIDAD MCP',
      description: 'Barreras de contención que garantizan que los agentes IA no ejecuten acciones destructivas en tu base Oracle.',
      policyModeTitle: 'MODO DE OPERACIÓN DEL FIREWALL',
      policyModeDesc: 'Define si los agentes IA pueden modificar datos o únicamente realizar consultas.',
      modeReadOnly: 'SOLO LECTURA ESTRICTO (SELECT ONLY)',
      modeReadOnlyDesc: 'Solo permite sentencias SELECT. Bloquea de forma automática INSERT, UPDATE, DELETE, DROP, ALTER y DDL.',
      modePermissive: 'PERMISIVO (MODIFICACIONES HABILITADAS)',
      modePermissiveDesc: 'Permite escrituras, excepto aquellas que coincidan con las palabras clave bloqueadas.',
      plsqlSwitchTitle: 'PERMITIR EJECUCIÓN DE BLOQUES PL/SQL',
      plsqlSwitchDesc: 'Habilita a los agentes IA a llamar oracle_execute_plsql para invocar procedimientos o paquetes.',
      plsqlEnabled: 'PL/SQL HABILITADO',
      plsqlDisabled: 'PL/SQL BLOQUEADO',
      maxRowsTitle: 'LÍMITE MÁXIMO DE FILAS POR CONSULTA MCP',
      maxRowsDesc: 'Protege el rendimiento de la base y el contexto del modelo limitando el tamaño del result set.',
      blockedKeywordsTitle: 'PALABRAS CLAVE SQL BLOQUEADAS',
      blockedKeywordsDesc: 'Cualquier consulta que contenga estas palabras será rechazada por el parser de seguridad.',
      addKeywordPlaceholder: 'ej. TRUNCATE',
      addBtn: 'AGREGAR',
      resetDefaultsBtn: 'RESTAURAR VALORES POR DEFECTO',
      savePolicyBtn: 'GUARDAR POLÍTICA DE SEGURIDAD',
      savingPolicyBtn: 'GUARDANDO...',
      savedSuccess: 'POLÍTICA APLICADA CON ÉXITO',
      validatorTitle: 'SIMULADOR Y PRUEBA DEL PARSER EN VIVO',
      validatorDesc: 'Comprueba cómo reacciona tu política ante cualquier sentencia SQL.',
      testQueryPlaceholder: 'Escribe una consulta SQL para evaluar...',
      testQueryBtn: 'EVALUAR CONSULTA',
      queryPermitted: 'PERMITIDA POR LA POLÍTICA',
      queryBlocked: 'BLOQUEADA POR LA POLÍTICA',
    },
    memory: {
      subsystem: "SUBSISTEMA DE MEMORIA DE PROYECTO",
      title: "MEMORIA DE PROYECTO",
      description: "Base de conocimiento por proyecto compartida entre sesiones de agentes (.dbridge/memory.db).",
      projects: "PROYECTOS",
      addProject: "AGREGAR CARPETA DE PROYECTO",
      forget: "OLVIDAR",
      forgetConfirm: "¿Quitar este proyecto de la lista? La base de datos de memoria NO se elimina.",
      noProjects: "Aún no hay proyectos registrados. Agrega una carpeta de proyecto para comenzar.",
      selectProject: "Selecciona un proyecto para inspeccionar su memoria.",
      missing: "NO ENCONTRADO",
      statObservations: "OBSERVACIONES",
      statDeleted: "ELIMINADAS",
      statSessions: "SESIONES",
      statOpenSessions: "SESIONES ABIERTAS",
      statPending: "RELACIONES PENDIENTES",
      statPrompts: "PROMPTS",
      viewObservations: "OBSERVACIONES",
      viewSessions: "SESIONES",
      viewRelations: "RELACIONES",
      searchPlaceholder: "Buscar en la memoria...",
      allTypes: "TODOS LOS TIPOS",
      allScopes: "TODOS LOS ALCANCES",
      includeDeleted: "Incluir eliminadas",
      newMemory: "NUEVA MEMORIA",
      refresh: "ACTUALIZAR",
      noObservations: "No se encontraron observaciones.",
      colType: "TIPO",
      colTitle: "TÍTULO",
      colTopicKey: "TOPIC KEY",
      colRevisions: "REV",
      colUpdated: "ACTUALIZADA",
      colScope: "ALCANCE",
      pinned: "FIJADA",
      deleted: "ELIMINADA",
      detailTitle: "OBSERVACIÓN",
      detailContent: "CONTENIDO",
      detailVersions: "HISTORIAL DE VERSIONES",
      detailRelations: "RELACIONES",
      noVersions: "Sin versiones anteriores.",
      noRelations: "Sin relaciones.",
      version: "Versión",
      duplicates: "Duplicados",
      created: "Creada",
      lastSeen: "Última vez vista",
      session: "Sesión",
      edit: "EDITAR",
      pin: "FIJAR",
      unpin: "DESFIJAR",
      softDelete: "ELIMINAR",
      restore: "RESTAURAR",
      hardDelete: "ELIMINAR DEFINITIVAMENTE",
      hardDeleteConfirm: "¿Eliminar definitivamente esta observación? Esta acción no se puede deshacer.",
      softDeleteConfirm: "¿Mover esta observación a eliminadas?",
      formNewTitle: "NUEVA MEMORIA",
      formEditTitle: "EDITAR MEMORIA",
      fieldType: "Tipo",
      fieldTitle: "Título",
      fieldTopicKey: "Topic key (opcional, actualiza si existe)",
      fieldScope: "Alcance",
      scopeProject: "proyecto",
      scopePersonal: "personal",
      fieldContent: "Contenido",
      saveBtn: "GUARDAR",
      savingBtn: "GUARDANDO...",
      cancelBtn: "CANCELAR",
      closeBtn: "CERRAR",
      saveResultCreated: "Memoria creada.",
      saveResultUpdated: "Memoria actualizada (upsert por topic key).",
      saveResultDeduplicated: "Duplicado detectado; se actualizó la memoria existente.",
      candidatesTitle: "POSIBLES CONFLICTOS",
      candidatesIncomplete: "La detección de conflictos fue incompleta.",
      sessionsEmpty: "No hay sesiones registradas.",
      colSessionId: "SESIÓN",
      colStarted: "INICIO",
      colEnded: "FIN",
      colObs: "OBS",
      colSummary: "RESUMEN",
      open: "ABIERTA",
      relationsPending: "PENDIENTES",
      relationsAll: "TODAS",
      relationsEmpty: "Sin relaciones.",
      judge: "JUZGAR",
      judgeRelation: "Relación",
      judgeReasoning: "Razonamiento",
      judgeApply: "APLICAR JUICIO",
      colSource: "ORIGEN",
      colTarget: "DESTINO",
      colRelation: "RELACIÓN",
      colStatus: "ESTADO",
    },
    hardening: {
      subsystem: "REPOSITORIO DE REGLAS DE HARDENING",
      title: "HARDENING",
      description: "Reglas base que los agentes deben seguir: globales, por workspace o por carpeta. Se gestionan aquí; los agentes solo pueden leerlas.",
      workspaces: "WORKSPACES",
      newWorkspace: "NUEVO WORKSPACE",
      editWorkspace: "EDITAR WORKSPACE",
      noWorkspaces: "No hay workspaces definidos.",
      wsName: "Nombre",
      wsDescription: "Descripción",
      wsRoots: "Carpetas raíz",
      wsAddRoot: "Agregar raíz",
      wsRootPlaceholder: "/ruta/absoluta",
      wsBrowse: "EXPLORAR",
      wsRemoveRoot: "Quitar",
      wsDeleteConfirm: "¿Eliminar este workspace? Todas sus reglas también se eliminarán.",
      rules: "REGLAS",
      newRule: "NUEVA REGLA",
      editRule: "EDITAR REGLA",
      noRules: "No se encontraron reglas.",
      filterScope: "TODOS LOS ALCANCES",
      filterWorkspace: "TODOS LOS WORKSPACES",
      filterQuery: "Buscar reglas...",
      filterDisabled: "Incluir deshabilitadas",
      colSeverity: "SEVERIDAD",
      colTitle: "TÍTULO",
      colScope: "ALCANCE / ORIGEN",
      colCategory: "CATEGORÍA",
      colKey: "CLAVE",
      colPriority: "PRIORIDAD",
      colEnabled: "HABILITADA",
      ruleScope: "Alcance",
      ruleWorkspace: "Workspace",
      ruleSelectWorkspace: "Selecciona un workspace...",
      preCommitTitle: "Pre-commit de Git",
      preCommitDescription: "Instala una comprobación opcional de cambios preparados. DBridge nunca modifica un hook existente.",
      preCommitAvailable: "No instalado",
      preCommitManaged: "Gestionado por DBridge",
      preCommitInactive: "Inactivo: Git requiere un hook ejecutable",
      preCommitExternal: "Hook existente: integración manual",
      preCommitManual: "Requiere integración manual",
      preCommitInstall: "Instalar pre-commit",
      preCommitRemove: "Retirar pre-commit",
      ruleCheckMode: "Aplicación",
      ruleCheckPromptOnly: "Solo instrucción",
      ruleCheckEnforced: "Comprobación configurada",
      ruleCheckPath: "Ruta prohibida",
      ruleCheckDiff: "Texto añadido prohibido",
      ruleCheckCommand: "Comando",
      ruleCheckArgv: "Argumentos (arreglo JSON)",
      ruleCheckGlob: "Patrón relativo al repositorio",
      ruleCheckApproval: "Guardar no autoriza la ejecución. Cada repositorio requiere una aprobación local.",
      ruleCheckInvalidArgv: "Introduce un arreglo JSON de cadenas que empiece con el ejecutable.",
      rulePath: "Ruta de carpeta",
      ruleTitle: "Título",
      ruleKey: "Clave (la misma clave reemplaza reglas menos específicas)",
      ruleCategory: "Categoría",
      ruleSeverity: "Severidad",
      rulePriority: "Prioridad",
      ruleTags: "Etiquetas (separadas por coma)",
      ruleEnabled: "Habilitada",
      ruleContent: "Contenido",
      scopeGlobal: "global",
      scopeWorkspace: "workspace",
      scopePath: "ruta",
      preview: "VISTA PREVIA EFECTIVA",
      previewDesc: "Elige una carpeta para ver las reglas ordenadas que recibiría un agente.",
      previewPick: "ELEGIR CARPETA",
      previewRun: "VISTA PREVIA",
      previewPathPlaceholder: "/ruta/absoluta/a/la/carpeta",
      previewWorkspaces: "WORKSPACES COINCIDENTES",
      previewRules: "REGLAS RESULTANTES",
      previewNone: "Ninguna regla aplica a esta carpeta.",
      previewOverrides: "reemplaza",
      exportBtn: "EXPORTAR",
      importBtn: "IMPORTAR",
      importMerge: "FUSIONAR",
      importReplace: "REEMPLAZAR",
      importTitle: "IMPORTAR REGLAS",
      importDesc: "Elige cómo aplicar el archivo importado.",
      importReplaceWarn: "Reemplazar elimina primero todos los workspaces y reglas existentes.",
      exported: "Exportado a",
      imported: "Importado",
      importedWorkspaces: "workspaces",
      importedRules: "reglas",
      saveBtn: "GUARDAR",
      savingBtn: "GUARDANDO...",
      cancelBtn: "CANCELAR",
      deleteBtn: "ELIMINAR",
      editBtn: "EDITAR",
      deleteRuleConfirm: "¿Eliminar esta regla?",
    },
    audit: {
      subsystem: '// TELEMETRÍA: AUDIT_TRAIL',
      title: 'REGISTRO DE AUDITORÍA EN VIVO (MCP CALLS)',
      description: 'Inspecciona cada solicitud de herramientas e intenciones de consultas enviadas por agentes de Inteligencia Artificial.',
      allowedCount: (count) => `PERMITIDAS: ${count}`,
      blockedCount: (count) => `BLOQUEADAS: ${count}`,
      clearLogsBtn: 'LIMPIAR REGISTROS',
      confirmClear: '¿Confirmas que deseas limpiar todos los registros de auditoría?',
      filterLabel: 'FILTRO:',
      filterAll: (count) => `TODOS (${count})`,
      filterAllowed: (count) => `PERMITIDAS (${count})`,
      filterBlocked: (count) => `BLOQUEADAS (${count})`,
      searchPlaceholder: 'Buscar por consulta, herramienta o cliente...',
      colTime: 'TIMESTAMP',
      colStatus: 'ESTADO',
      colTool: 'HERRAMIENTA',
      colClient: 'CLIENTE',
      colLatency: 'LATENCIA',
      colQuery: 'CONSULTA / INTENCIÓN',
      emptyLogs: 'No hay eventos registrados aún. Las llamadas de MCP aparecerán en tiempo real.',
      statusAllowed: 'PERMITIDA',
      statusBlocked: 'BLOQUEADA',
      drawerTitle: 'DETALLE DEL EVENTO DE AUDITORÍA',
      drawerTimestamp: 'TIMESTAMP:',
      drawerTool: 'HERRAMIENTA MCP:',
      drawerClient: 'CLIENTE / AGENTE:',
      drawerExecutionTime: 'TIEMPO DE EJECUCIÓN:',
      drawerReason: 'MOTIVO DE SEGURIDAD / BLOQUEO:',
      drawerSqlPayload: 'SENTENCIA SQL / PAYLOAD:',
      drawerMcpParams: 'PARÁMETROS COMPLETOS MCP:',
      colTarget: 'DESTINO',
      verifyBtn: 'VERIFICAR INTEGRIDAD',
      verifyOk: (e, s) => `✓ Cadenas de hash íntegras: ${e} entradas en ${s} sesiones`,
      verifyFail: (n) => `✕ ${n} problema(s) de integridad`,
      drawerExit: 'CÓDIGO DE SALIDA:',
      drawerHash: 'HASH DE CADENA:',
      drawerOutput: 'SALIDA:',
      drawerTarget: 'DESTINO:',
      persistedAt: 'Registro append-only:',
    },
    mcpModal: {
      title: '// CONFIGURACIÓN_SERVIDOR_MCP',
      telemetryTitle: 'ESTADO // TELEMETRÍA',
      statusActive: 'ESCUCHANDO & SALUDABLE',
      statusOffline: 'DETENIDO',
      httpSsePortLabel: 'PUERTO HTTP / SSE LISTENER',
      restartBtn: 'APLICAR & REINICIAR',
      restartingBtn: 'REINICIANDO...',
      quickTab: 'INSTALACIÓN 1-CLIC',
      vscodeTab: 'VS CODE / COPILOT',
      intellijTab: 'INTELLIJ IDEA',
      claudeTab: 'CLAUDE DESKTOP',
      tab1ClickTitle: 'INTEGRACIONES ASISTIDAS EN 1 CLIC',
      tab1ClickDesc: `Presiona un botón para registrar ${__APP_NAME__} automáticamente en la configuración de tu asistente IA.`,
      installClaudeBtn: 'CONFIGURAR CLAUDE DESKTOP',
      installVSCodeBtn: 'CONFIGURAR VS CODE',
      installVSCodeCommandBtn: 'CONFIGURAR VS CODE (MODO COMANDO / STDIO)',
      inspectionMode: 'Inspección: fijar la conexión activa al iniciar; deshabilitar PL/SQL y cambios de conexión.',
      installVSCodeSseBtn: 'CONFIGURAR VS CODE (MODO RED / SSE)',
      vscodeModeCommand: 'MODO COMANDO CLI (STDIO - RECOMENDADO PARA COPILOT / EN PATH)',
      vscodeModeSse: 'MODO HTTP · 127.0.0.1 + TOKEN BEARER (REQUIERE LA APP DBRIDGE ABIERTA)',
      installCursorBtn: 'CONFIGURAR CURSOR (~/.cursor/mcp.json)',
      manualEndpointsTitle: 'ENDPOINTS DE RED ACTIVOS',
      sseEndpointLabel: 'URL DE PROTOCOLO SSE:',
      httpEndpointLabel: 'DIRECTA HTTP/JSON-RPC:',
      cliStdioTitle: 'COMANDO CLI MODO STDIO',
      vscodeGuideTitle: 'CONFIGURACIÓN PARA VS CODE Y GITHUB COPILOT',
      vscodeGuideStep1: `1. VS Code (modo agente de Copilot) lanza ${__APP_NAME__} por STDIO desde el mcp.json de usuario o del workspace. Usa la lista de descubrimiento de arriba o pega uno de los bloques siguientes.`,
      vscodeGuideStep2: `2. Abre Copilot Chat en modo Agent → Tools: aparecen las herramientas Oracle y SSH de ${__APP_NAME__}. HTTP requiere la cabecera con el token bearer.`,
      intellijGuideTitle: 'CONFIGURACIÓN PARA INTELLIJ IDEA (WINDOWS & MACOS)',
      intellijGuideDesc: `Configura ${__APP_NAME__} en IntelliJ IDEA mediante el menú Model Context Protocol:`,
      intellijStep1: '1. Copilot para JetBrains y Junie se configuran automáticamente desde la lista de descubrimiento de arriba.',
      intellijStep2: '2. Para JetBrains AI Assistant: Settings → Tools → AI Assistant → Model Context Protocol (MCP) → Add → Command (STDIO).',
      intellijStep3: `3. Nómbralo "${__APP_MCP__}" y pega este JSON (o el comando y sus argumentos):`,
      claudeGuideTitle: 'CONFIGURACIÓN PARA CLAUDE DESKTOP',
      claudeGuideDesc: 'Claude Desktop lee servidores desde ~/Library/Application Support/Claude/claude_desktop_config.json en macOS, o %APPDATA%\\Claude\\claude_desktop_config.json en Windows.',
    },
    ssh: {
      subsystem: 'SUBSISTEMA // PUENTE_SSH',
      title: 'HOSTS SSH',
      description: `Máquinas remotas en las que los agentes MCP pueden operar. ${__APP_NAME__} guarda las credenciales en el llavero del SO, fija las claves de host y aplica una política de comandos por host.`,
      newBtn: 'NUEVO HOST SSH',
      emptyTitle: 'SIN HOSTS SSH',
      emptyDesc: 'Agrega una máquina con contraseña o clave privada (OpenSSH, PEM o PuTTY .ppk). Los agentes nunca ven las credenciales.',
      mcpAccess: 'ACCESO MCP',
      mcpOn: 'EXPUESTO A MCP',
      mcpOff: 'OCULTO A MCP',
      hostKey: 'CLAVE DE HOST',
      hostKeyTrusted: 'FIJADA',
      hostKeyMissing: 'NO CONFIABLE — PRUEBA PARA VERIFICAR',
      auth: 'AUTENTICACIÓN',
      authPassword: 'CONTRASEÑA',
      authKey: 'CLAVE PRIVADA',
      mode: 'POLÍTICA',
      modeReadOnly: 'SOLO LECTURA',
      modeAllowlist: 'LISTA BLANCA',
      modeFull: 'COMPLETO',
      testBtn: 'PROBAR',
      testing: 'PROBANDO...',
      trustBtn: 'CONFIAR EN ESTA HUELLA',
      trustConfirm: (fp, keyFile) => `Confía en esta clave solo si coincide con la huella real del servidor (p. ej. ssh-keygen -lf ${keyFile} en el servidor):\n\n${fp}\n\n¿Confiar?`,
      verifyHostKeyHint: 'Host accesible. Verifica esta huella por otro canal y confía en ella antes de enviar credenciales.',
      connectedTrusted: 'Conectado y autenticado; la clave del host coincide con la huella fijada.',
      mismatchWarning: 'LA CLAVE DEL HOST CAMBIÓ. El servidor presentó una clave distinta a la fijada. No confíes salvo que el servidor se haya reinstalado legítimamente.',
      knownHostsMatch: 'Coincide con ~/.ssh/known_hosts',
      knownHostsNoMatch: 'No está en ~/.ssh/known_hosts',
      confirmDelete: '¿Eliminar este host SSH y purgar sus credenciales del llavero del SO?',
      confirmFull: 'El modo COMPLETO permite a los agentes ejecutar cualquier comando (pipes, sudo, escrituras) salvo los patrones denegados. Usa una cuenta de mínimo privilegio. ¿Continuar?',
      modalNew: '// NUEVO_HOST_SSH',
      modalEdit: '// EDITAR_HOST_SSH',
      name: 'NOMBRE',
      host: 'HOST',
      port: 'PUERTO',
      username: 'USUARIO',
      descriptionLabel: 'PROPÓSITO (visible para agentes)',
      descriptionHint: 'p. ej. Servidor web de staging – nginx + logs de la app',
      password: 'CONTRASEÑA',
      passwordStored: '•••••••• guardada en el llavero (deja vacío para conservar)',
      privateKey: 'CLAVE PRIVADA',
      loadKeyFile: 'CARGAR ARCHIVO DE CLAVE',
      pasteKey: 'o pega la clave (OpenSSH / PEM / PuTTY .ppk)',
      keyStored: (name) => `Clave guardada en el llavero: ${name}`,
      passphrase: 'FRASE DE PASO DE LA CLAVE',
      passphraseStored: '•••••••• guardada (deja vacío para conservar)',
      clearPassphrase: 'eliminar frase de paso guardada',
      keyHint: `${__APP_NAME__} lee el archivo y lo guarda en el llavero del SO; puedes borrar el original después.`,
      policyTitle: 'POLÍTICA DE COMANDOS DEL AGENTE',
      modeReadOnlyDesc: 'Comandos de inspección curados (ls, cat, df, ps, systemctl status, journalctl…). Sin pipes, redirecciones ni expansiones. Archivos secretos rechazados.',
      modeAllowlistDesc: 'Solo los prefijos de comando que listes abajo. Sin sintaxis de shell.',
      modeFullDesc: 'Cualquier comando, incluidos pipes y escrituras. Los patrones denegados siguen aplicando.',
      allowedCommands: 'PREFIJOS DE COMANDO PERMITIDOS (uno por línea)',
      allowedCommandsHint: 'systemctl restart myapp\ndocker compose -f /srv/app.yml ps',
      deniedPatterns: 'PATRONES DENEGADOS (regex, uno por línea, todos los modos)',
      deniedPatternsHint: 'Expresiones regulares sin distinguir mayúsculas',
      allowFileRead: 'Permitir ssh_read_file',
      timeout: 'TIEMPO LÍMITE (s)',
      maxOutput: 'SALIDA MÁX. (KB)',
      rate: 'CMDS / MIN',
      requiredError: 'Nombre, host y usuario son obligatorios.',
      saving: 'GUARDANDO...',
      securityNote: `Usa una cuenta dedicada de mínimo privilegio. Las políticas limitan lo que ${__APP_NAME__} reenvía; los permisos del SO remoto son la frontera final.`,
    },
    clients: {
      title: 'DESCUBRIMIENTO EN IDEs Y AGENTES',
      desc: `Registra ${__APP_NAME__} en los clientes MCP instalados en esta máquina. Descubrirán todas las herramientas (Oracle + SSH) en su próximo inicio.`,
      detected: 'DETECTADO',
      notDetected: 'NO ENCONTRADO',
      configured: 'CONFIGURADO',
      configureBtn: 'CONFIGURAR',
      reconfigureBtn: 'ACTUALIZAR',
      workspaceBtn: 'ELEGIR CARPETA Y CONFIGURAR',
      transport: 'TRANSPORTE',
      transportStdio: 'STDIO (recomendado, sin red)',
      transportHttp: 'HTTP + token (127.0.0.1)',
      noSsh: 'Ocultar herramientas SSH (--no-ssh)',
      tokenTitle: 'TOKEN BEARER HTTP',
      tokenDesc: 'El transporte HTTP escucha solo en 127.0.0.1 y exige este token. Rótalo si se filtra.',
      showToken: 'VER',
      hideToken: 'OCULTAR',
      rotateToken: 'ROTAR',
      confirmRotate: 'Rotar rompe todos los clientes HTTP hasta reconfigurarlos. ¿Continuar?',
      launchCommand: 'COMANDO DE ARRANQUE STDIO',
      restartClientHint: 'Reinicia o recarga el cliente (VS Code: “MCP: List Servers” → Restart) para aplicar los cambios.',
    },
    languageModal: {
      title: '// CONFIGURACIÓN_DE_IDIOMA',
      description: 'Selecciona el idioma preferido para la interfaz de la aplicación.',
      englishTitle: 'ENGLISH',
      englishDesc: 'Idioma predeterminado / Telemetría y Controles',
      spanishTitle: 'ESPAÑOL',
      spanishDesc: 'Localización completa en español / Telemetría y Controles',
      activeBadge: 'ACTIVO',
      autoDetectNotice: 'Detección automática al iniciar según el SO. Tu elección se guarda localmente.',
      closeBtn: 'CERRAR',
    },
  },
};
