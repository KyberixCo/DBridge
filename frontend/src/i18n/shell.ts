// Strings for the redesigned application shell (sidebar, overview, wizards,
// settings, activity filters). Existing feature strings stay in translations.ts.


export interface CtxStrings {
  selector: { label: string; global: string; newProject: string; globalHint: string; projectHint: (n: number) => string };
  pill: { global: string; db: string; noDb: string; tooltip: string };
  nav: { projects: string };
  chips: { global: string; projects: (n: number) => string; none: string; visibleHere: string; hiddenHere: string; notExposed: string };
  visibility: { title: string; globalToggle: string; globalHint: string; linkedIn: string; notLinked: string; openProject: string; saveFailed: string };
  harness: {
    title: string; desc: string; installed: string; notInstalled: string; install: string; sync: string; forceSync: string; uninstall: string;
    uninstallConfirm: string; uninstallMsg: string; forceConfirm: string; forceMsg: string; saveSettings: string; saved: string;
    behaviour: string; autoSync: string; autoSyncHint: string; embedMust: string; embedMustHint: string; localOnly: string; localOnlyHint: string;
    targets: string; tCopilot: string; tCopilotHint: string; tAgents: string; tAgentsHint: string; tRepo: string; tRepoHint: string; tRoles: string; tRolesHint: string; tCopilotHook: string; tCopilotHookHint: string;
    roles: string; rolesHint: string; role: string; enabled: string; models: string; effort: string; effortInherit: string; modelPlaceholder: string;
    roleNames: Record<string, string>; roleHints: Record<string, string>;
    methodology: string; mOdd: string; mOddHint: string; mTest: string; mTestHint: string; mMemory: string; mMemoryHint: string; mClose: string; mCloseHint: string;
    exemption: string; exemptionHint: string; files: string; noFiles: string; preview: string; level: string; file: string; status: string;
    levels: Record<string, string>; statuses: Record<string, string>; actions: Record<string, string>; result: (written: number, skipped: number, failed: number) => string;
    autoSynced: (n: number) => string; reloadHint: string;
  };
  projects: {
    title: string; description: string; newBtn: string; emptyTitle: string; emptyDesc: string; select: string;
    tabOverview: string; tabResources: string; tabMemory: string; tabRules: string; tabAgent: string;
    useContext: string; currentContext: string; name: string; descriptionLabel: string; repos: string; reposHint: string;
    addRepo: string; browse: string; removeRepo: string; repoPlaceholder: string; noRepos: string; save: string; saving: string; saved: string;
    delete: string; deleteConfirm: string; nameRequired: string; overlapHint: string;
    sees: string; seesGlobal: string; seesDb: string; seesDefault: string; seesSsh: string; seesRules: string; seesMemory: string; none: string;
    resDbTitle: string; resDbHint: string; resSshTitle: string; resSshHint: string; alwaysVisible: string; linked: string;
    defaultDb: string; defaultDbHint: string; defaultAuto: string; noDbs: string; noSsh: string; sshNotExposed: string; sshUntrusted: string;
    memoryHint: string; rulesHint: string; agentTitle: string; agentDesc: string; agentFolder: (p: string) => string; agentPickRoot: string; agentOtherFolder: string; agentNoRepos: string;
    wizardTitle: string; stepBasics: string; stepRepos: string; stepResources: string; create: string; skipResources: string;
    memoryLayers: string;
  };
  memory: {
    tabGlobal: string; tabProposals: (n: number) => string; tabRepos: string; globalHint: string; reposHint: string;
    repoPicker: string; noRepoInProject: string; layerInherited: string; layerRepo: string; layerProject: string; layerGlobal: string;
    contextMismatch: string; inheritedHint: string; selectRepo: string; noProjectLayer: string;
    promoteProject: string; promoteGlobal: string; promoteConfirmProject: string; promoteConfirmGlobal: string; promoted: string;
    proposalsTitle: string; proposalsDesc: string; approve: string; reject: string; rejectTitle: string; rejectConfirm: string; noProposals: string;
    layerBadge: string; projectLayerOf: (name: string) => string;
  };
  overview: { contextTitle: (name: string) => string; seesTitle: string; stepProject: string; stepProjectHint: string; stepProjectAction: string; switchTo: string };
}

export interface ShellStrings {
  ctx: CtxStrings;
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
  trace: {
    timeline: string; legacy: string; description: string; filters: string; applyFilters: string;
    agent: string; project: string; tool: string; outcome: string; from: string; until: string;
    outcomes: Record<'success' | 'error' | 'blocked' | 'cancelled' | 'notification', string>;
    invalidDates: string; listFailed: string; detailFailed: string; verifyFailed: string; empty: string; older: string;
    session: string; unknownAgent: string; unknownMethod: string; method: string; target: string; duration: string;
    request: string; response: string; noSnapshot: string; verified: (entries: number) => string;
    compliance: {
      title: string; description: string; empty: string; loadFailed: string;
      session: string; agent: string; started: string; status: string;
      hardeningRules: string; memContext: string; firstOtherTool: string; none: string;
      statuses: Record<'observed' | 'not_observed' | 'insufficient', string>;
      toolStates: Record<'success' | 'late' | 'failed' | 'missing', string>;
    };
    retention: { title: string; description: string; days: string; decreaseWarning: string; loadFailed: string; saveFailed: string; saved: string };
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
  ctx: {
    selector: {
      label: 'Context',
      global: 'Global',
      newProject: 'New project…',
      globalHint: 'Agents see global resources and memory.',
      projectHint: (n) => `Agents see global resources plus ${n} linked.`,
    },
    pill: { global: 'Global', db: 'DB', noDb: 'no DB', tooltip: 'What an agent sees in the selected context. Click for the overview.' },
    nav: { projects: 'Projects' },
    chips: {
      global: 'Global',
      projects: (n) => (n === 1 ? '1 project' : `${n} projects`),
      none: 'Not visible to agents',
      visibleHere: 'Visible here',
      hiddenHere: 'Not visible here',
      notExposed: 'Not exposed',
    },
    visibility: {
      title: 'Visibility',
      globalToggle: 'Visible in every context (Global)',
      globalHint: 'Global resources are visible to agents in any project. Otherwise only projects that link it can see it.',
      linkedIn: 'Linked in projects',
      notLinked: 'Not linked to any project.',
      openProject: 'Open project',
      saveFailed: 'Could not change visibility',
    },
    harness: {
      title: 'Agent harness',
      desc: 'Injects the DBridge contract (mandatory protocol, methodology and MUST rules) into the instruction files Copilot loads by itself, at workspace level (each project folder) and at repository level (each repository inside it).',
      installed: 'Installed',
      notInstalled: 'Not installed',
      install: 'Install',
      sync: 'Sync',
      forceSync: 'Force sync',
      uninstall: 'Uninstall',
      uninstallConfirm: 'Uninstall the agent harness?',
      uninstallMsg: 'DBridge blocks and files are removed from every folder of this project. Your own content is kept, and blocks you edited by hand are kept too.',
      forceConfirm: 'Overwrite hand-edited blocks?',
      forceMsg: 'Blocks you edited by hand inside the DBridge markers will be replaced. Content outside the markers is never touched.',
      saveSettings: 'Save settings',
      saved: 'Settings saved',
      behaviour: 'Behaviour',
      autoSync: 'Sync automatically',
      autoSyncHint: 'Rewrite the files when rules, the project or these settings change.',
      embedMust: 'Embed MUST rules',
      embedMustHint: 'Copy the MUST rules into the files so the agent sees them even if it never calls hardening_get_rules.',
      localOnly: 'Keep out of git',
      localOnlyHint: 'Add written files to each repository\'s .git/info/exclude (local only; files already tracked stay tracked).',
      targets: 'Files',
      tCopilot: '.github/copilot-instructions.md',
      tCopilotHint: 'Loaded by Copilot in VS Code and IntelliJ for every chat.',
      tAgents: 'AGENTS.md',
      tAgentsHint: 'For Copilot, Codex and other agents that read AGENTS.md. Duplicates the contract when Copilot also loads the file above.',
      tRepo: 'Repository rules at workspace level',
      tRepoHint: '.github/instructions/dbridge-repo-*.instructions.md with applyTo, so each repository\'s rules apply when the master folder is open.',
      tRoles: 'Role agents',
      tRolesHint: '.github/agents/dbridge-*.agent.md: an orchestrator that delegates to explorer, implementer, verifier and reviewer subagents.',
      tCopilotHook: '.github/hooks/dbridge-advisory.json',
      tCopilotHookHint: 'Advisory VS Code Copilot harness hook that calls dbridge hook at session start. Off by default; never enforces or changes IDE settings.',
      roles: 'Role agents and models',
      rolesHint: 'Pick a cheaper model for roles that only read and a capable one for the roles that decide or write. Use the model name shown in Copilot\'s model picker; several names separated by commas are tried in order; empty uses the model selected in the chat.',
      role: 'Role',
      enabled: 'On',
      models: 'Models (in order of preference)',
      effort: 'Reasoning',
      effortInherit: 'default',
      modelPlaceholder: 'Model of the chat',
      roleNames: { orchestrator: 'Orchestrator', explorer: 'Explorer', implementer: 'Implementer', verifier: 'Verifier', reviewer: 'Reviewer' },
      roleHints: {
        orchestrator: 'Plans, delegates and answers. Capable model.',
        explorer: 'Read-only code mapping. Cheap, fast model.',
        implementer: 'Writes one bounded unit, test first. Mid-tier model.',
        verifier: 'Runs checks independently, no edits. Mid-tier model.',
        reviewer: 'Read-only diff review. Cheap or mid-tier model.',
      },
      methodology: 'Methodology',
      mOdd: 'Authorize, explore, classify',
      mOddHint: 'Read-only unless a change is requested; read the code first; plan work that would not survive a new session.',
      mTest: 'Test first',
      mTestHint: 'Failing test before the fix when a deterministic test applies.',
      mMemory: 'Memory protocol',
      mMemoryHint: 'mem_context at start, mem_save while working, mem_session_end at the end.',
      mClose: 'Close report',
      mCloseHint: 'Report what was verified, failed, skipped or remains.',
      exemption: 'Exemption',
      exemptionHint: 'Tasks that may skip the protocol. Empty uses the default (isolated scripts, one-off commands, general questions).',
      files: 'Managed files',
      noFiles: 'No files: add repositories to the project or enable a file type.',
      preview: 'Preview',
      level: 'Level',
      file: 'File',
      status: 'Status',
      levels: { workspace: 'Workspace', repo: 'Repository', 'workspace+repo': 'Workspace + repo' },
      statuses: { missing: 'Missing', current: 'Up to date', outdated: 'Outdated', modified: 'Edited by hand', stale: 'No longer needed', broken: 'Damaged markers' },
      actions: { written: 'written', removed: 'removed', skipped: 'kept (edited)', failed: 'failed', none: 'unchanged' },
      result: (w, s, f) => `${w} written, ${s} kept (edited by hand), ${f} failed`,
      autoSynced: (n) => `Agent harness re-synced in ${n} project(s)`,
      reloadHint: 'Copilot reads these files when a chat starts: open a new chat after syncing.',
    },
    projects: {
      title: 'Projects',
      description: 'A project groups repositories with the databases, SSH hosts, rules and memory its agents may use.',
      newBtn: 'New project',
      emptyTitle: 'No projects yet',
      emptyDesc: 'Create a project to give the agents of a set of repositories their own databases, hosts, rules and memory.',
      select: 'Select a project.',
      tabOverview: 'Overview',
      tabResources: 'Resources',
      tabMemory: 'Memory',
      tabRules: 'Rules',
      tabAgent: 'Connect agent',
      useContext: 'Use this context',
      currentContext: 'Current context',
      name: 'Name',
      descriptionLabel: 'Description',
      repos: 'Repositories',
      reposHint: 'Folders whose agents belong to this project. A folder can belong to one project only.',
      addRepo: 'Add',
      browse: 'Browse…',
      removeRepo: 'Remove repository',
      repoPlaceholder: '/absolute/path/to/repo',
      noRepos: 'No repositories yet.',
      save: 'Save changes',
      saving: 'Saving…',
      saved: 'Project saved.',
      delete: 'Delete project',
      deleteConfirm: 'The project, its links and its project memory layer will no longer be available to agents. Resources and repositories are not deleted.',
      nameRequired: 'A name is required.',
      overlapHint: 'One of these folders is already part of another project.',
      sees: 'What agents see here',
      seesGlobal: 'global',
      seesDb: 'Databases',
      seesDefault: 'Default database',
      seesSsh: 'SSH hosts',
      seesRules: 'Project rules',
      seesMemory: 'Memory layers',
      none: 'none',
      resDbTitle: 'Databases',
      resDbHint: 'Link the connections agents may use in this project.',
      resSshTitle: 'SSH hosts',
      resSshHint: 'Link the hosts agents may reach from this project. They must also be exposed and have a trusted host key.',
      alwaysVisible: 'Global · always visible',
      linked: 'Linked',
      defaultDb: 'Default database',
      defaultDbHint: 'Used by agents in this project. Without one, the global active connection is used when visible.',
      defaultAuto: 'Global active connection',
      noDbs: 'No database connections yet.',
      noSsh: 'No SSH hosts yet.',
      sshNotExposed: 'not exposed to agents',
      sshUntrusted: 'host key not trusted',
      memoryHint: 'Knowledge shared by every repository of this project.',
      rulesHint: 'Rules that apply only to this project.',
      agentTitle: 'Connect an agent',
      agentDesc: 'Configure an agent client for this project. It starts in the project folder, so it sees this project.',
      agentFolder: (p) => `Workspace folder: ${p}`,
      agentPickRoot: 'Repository to open',
      agentOtherFolder: 'Choose another folder…',
      agentNoRepos: 'Add a repository first, or choose a folder when configuring.',
      wizardTitle: 'New project',
      stepBasics: 'Basics',
      stepRepos: 'Repositories',
      stepResources: 'Resources',
      create: 'Create project',
      skipResources: 'You can link resources later from the Resources tab.',
      memoryLayers: 'repo, project, global',
    },
    memory: {
      tabGlobal: 'Global',
      tabProposals: (n) => (n > 0 ? `Proposals (${n})` : 'Proposals'),
      tabRepos: 'Repositories',
      globalHint: 'Knowledge every agent sees, in any project.',
      reposHint: 'Browse the memory of any registered repository.',
      repoPicker: 'Repository',
      noRepoInProject: 'This project has no repositories. Add one to browse repository memory.',
      layerInherited: 'Inherited',
      layerRepo: 'Repo',
      layerProject: 'Project',
      layerGlobal: 'Global',
      contextMismatch: 'This repository does not resolve to the selected project. Check the project folders.',
      inheritedHint: 'Closest layer wins when two entries share a topic key. Select the source layer to edit.',
      selectRepo: 'Select a repository.',
      noProjectLayer: 'Select a project to browse its memory.',
      promoteProject: 'Promote to project',
      promoteGlobal: 'Promote to global',
      promoteConfirmProject: 'Copy this entry to the project layer and soft-delete it here?',
      promoteConfirmGlobal: 'Copy this entry to the global layer and soft-delete it here? Every agent will see it.',
      promoted: 'Promoted.',
      proposalsTitle: 'Global proposals',
      proposalsDesc: 'Agents cannot write to global memory directly. Review what they propose before everyone sees it.',
      approve: 'Approve',
      reject: 'Reject',
      rejectTitle: 'Reject proposal',
      rejectConfirm: 'The proposal will be deleted.',
      noProposals: 'No pending proposals.',
      layerBadge: 'Layer',
      projectLayerOf: (name) => `Project memory: ${name}`,
    },
    overview: {
      contextTitle: (name) => `What agents see in ${name}`,
      seesTitle: 'Agent view',
      stepProject: 'Create a project',
      stepProjectHint: 'Optional: give a set of repositories their own databases, hosts, rules and memory.',
      stepProjectAction: 'New project',
      switchTo: 'Open project',
    },
  },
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
    stepAgentHint: `Register ${__APP_NAME__} in your AI client (Claude, VS Code, Cursor...).`,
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
  trace: {
    timeline: 'MCP timeline',
    legacy: 'Legacy audit',
    description: 'Review sanitized MCP exchanges. Only recorded sessions are grouped; stateless HTTP requests appear individually.',
    filters: 'Filter MCP activity', applyFilters: 'Apply filters',
    agent: 'Agent', project: 'Project', tool: 'Tool', outcome: 'Outcome', from: 'From date', until: 'Through date',
    outcomes: { success: 'Success', error: 'Error', blocked: 'Blocked', cancelled: 'Cancelled', notification: 'Notification' },
    invalidDates: 'Enter a valid date range.',
    listFailed: 'Could not load MCP activity. Try again.',
    detailFailed: 'Could not load this exchange. It may have expired. Close and reopen it to retry.',
    verifyFailed: 'Could not verify MCP trace integrity.',
    empty: 'No MCP exchanges match these filters.', older: 'Load older exchanges',
    session: 'Session', unknownAgent: 'Agent not identified', unknownMethod: 'Method not recorded', method: 'Method', target: 'Resource', duration: 'Duration',
    request: 'Sanitized request', response: 'Sanitized response', noSnapshot: 'No snapshot recorded.',
    verified: (entries) => `Integrity verified for ${entries} retained ${entries === 1 ? 'exchange' : 'exchanges'}.`,
    compliance: {
      title: 'Session-start compliance',
      description: 'Derived only from recorded DBridge MCP calls of each session: whether hardening_get_rules and mem_context both completed successfully before the first other tool call. It does not observe other IDE actions.',
      empty: 'No recorded MCP sessions yet.', loadFailed: 'Could not load session compliance.',
      session: 'Session', agent: 'Agent', started: 'Started', status: 'Status',
      hardeningRules: 'hardening_get_rules', memContext: 'mem_context', firstOtherTool: 'First other tool', none: 'None',
      statuses: { observed: 'Observed', not_observed: 'Not observed', insufficient: 'Insufficient evidence' },
      toolStates: { success: 'Before other tools', late: 'After other tool', failed: 'Failed', missing: 'Not called' },
    },
    retention: {
      title: 'MCP trace retention',
      description: `${__APP_NAME__} keeps MCP exchanges for 30 days by default. Older exchanges are removed automatically. This setting applies to desktop and stdio traces, not legacy audit history.`,
      days: 'Retention (days)', decreaseWarning: 'Reducing retention can permanently remove older MCP exchanges.',
      loadFailed: 'Could not load the retention setting.', saveFailed: 'Could not save the retention setting.', saved: 'Retention setting saved.',
    },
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
  ctx: {
    selector: {
      label: 'Contexto',
      global: 'Global',
      newProject: 'Nuevo proyecto…',
      globalHint: 'Los agentes ven los recursos y la memoria globales.',
      projectHint: (n) => `Los agentes ven los recursos globales y ${n} vinculados.`,
    },
    pill: { global: 'Global', db: 'BD', noDb: 'sin BD', tooltip: 'Lo que ve un agente en el contexto seleccionado. Clic para ver el resumen.' },
    nav: { projects: 'Proyectos' },
    chips: {
      global: 'Global',
      projects: (n) => (n === 1 ? '1 proyecto' : `${n} proyectos`),
      none: 'No visible para agentes',
      visibleHere: 'Visible aquí',
      hiddenHere: 'No visible aquí',
      notExposed: 'No expuesto',
    },
    visibility: {
      title: 'Visibilidad',
      globalToggle: 'Visible en todos los contextos (Global)',
      globalHint: 'Los recursos globales son visibles para los agentes de cualquier proyecto. Si no, solo los ven los proyectos que lo vinculan.',
      linkedIn: 'Vinculado en proyectos',
      notLinked: 'No está vinculado a ningún proyecto.',
      openProject: 'Abrir proyecto',
      saveFailed: 'No se pudo cambiar la visibilidad',
    },
    harness: {
      title: 'Harness de agentes',
      desc: 'Inyecta el contrato de DBridge (protocolo obligatorio, metodología y reglas MUST) en los ficheros de instrucciones que Copilot carga por sí mismo, a nivel de workspace (cada carpeta del proyecto) y de repositorio (cada repositorio dentro).',
      installed: 'Instalado',
      notInstalled: 'No instalado',
      install: 'Instalar',
      sync: 'Sincronizar',
      forceSync: 'Forzar sincronización',
      uninstall: 'Desinstalar',
      uninstallConfirm: '¿Desinstalar el harness de agentes?',
      uninstallMsg: 'Se eliminan los bloques y ficheros de DBridge de todas las carpetas del proyecto. Tu contenido se conserva, y también los bloques que editaste a mano.',
      forceConfirm: '¿Sobrescribir bloques editados a mano?',
      forceMsg: 'Se reemplazarán los bloques que editaste dentro de los marcadores de DBridge. El contenido fuera de los marcadores nunca se toca.',
      saveSettings: 'Guardar ajustes',
      saved: 'Ajustes guardados',
      behaviour: 'Comportamiento',
      autoSync: 'Sincronizar automáticamente',
      autoSyncHint: 'Reescribe los ficheros cuando cambian las reglas, el proyecto o estos ajustes.',
      embedMust: 'Incluir reglas MUST',
      embedMustHint: 'Copia las reglas MUST en los ficheros para que el agente las vea aunque nunca llame a hardening_get_rules.',
      localOnly: 'Mantener fuera de git',
      localOnlyHint: 'Añade los ficheros escritos al .git/info/exclude de cada repositorio (solo local; los ya versionados siguen versionados).',
      targets: 'Ficheros',
      tCopilot: '.github/copilot-instructions.md',
      tCopilotHint: 'Copilot lo carga en VS Code e IntelliJ en cada chat.',
      tAgents: 'AGENTS.md',
      tAgentsHint: 'Para Copilot, Codex y otros agentes que leen AGENTS.md. Duplica el contrato si Copilot también carga el fichero anterior.',
      tRepo: 'Reglas de repositorio a nivel de workspace',
      tRepoHint: '.github/instructions/dbridge-repo-*.instructions.md con applyTo, para que las reglas de cada repositorio apliquen al abrir la carpeta maestra.',
      tRoles: 'Agentes por rol',
      tRolesHint: '.github/agents/dbridge-*.agent.md: un orquestador que delega en subagentes explorador, implementador, verificador y revisor.',
      tCopilotHook: '.github/hooks/dbridge-advisory.json',
      tCopilotHookHint: 'Hook asesor del harness Copilot de VS Code que ejecuta dbridge hook al inicio de sesión. Desactivado por defecto; nunca impone reglas ni cambia ajustes del IDE.',
      roles: 'Agentes por rol y modelos',
      rolesHint: 'Elige un modelo barato para los roles que solo leen y uno capaz para los que deciden o escriben. Usa el nombre que muestra el selector de modelos de Copilot; varios nombres separados por comas se prueban en orden; vacío usa el modelo elegido en el chat.',
      role: 'Rol',
      enabled: 'Activo',
      models: 'Modelos (por orden de preferencia)',
      effort: 'Razonamiento',
      effortInherit: 'por defecto',
      modelPlaceholder: 'Modelo del chat',
      roleNames: { orchestrator: 'Orquestador', explorer: 'Explorador', implementer: 'Implementador', verifier: 'Verificador', reviewer: 'Revisor' },
      roleHints: {
        orchestrator: 'Planifica, delega y responde. Modelo capaz.',
        explorer: 'Mapea el código en solo lectura. Modelo barato y rápido.',
        implementer: 'Escribe una unidad acotada, test primero. Modelo intermedio.',
        verifier: 'Ejecuta comprobaciones de forma independiente, sin editar. Modelo intermedio.',
        reviewer: 'Revisa el diff en solo lectura. Modelo barato o intermedio.',
      },
      methodology: 'Metodología',
      mOdd: 'Autorizar, explorar, clasificar',
      mOddHint: 'Solo lectura salvo que se pida un cambio; leer el código primero; planificar el trabajo que no sobreviviría a una nueva sesión.',
      mTest: 'Test primero',
      mTestHint: 'Test que falla antes del arreglo cuando aplica un test determinista.',
      mMemory: 'Protocolo de memoria',
      mMemoryHint: 'mem_context al inicio, mem_save durante el trabajo, mem_session_end al final.',
      mClose: 'Informe de cierre',
      mCloseHint: 'Informar qué se verificó, falló, se omitió o queda pendiente.',
      exemption: 'Exención',
      exemptionHint: 'Tareas que pueden saltarse el protocolo. Vacío usa la de por defecto (scripts aislados, comandos puntuales, preguntas generales).',
      files: 'Ficheros gestionados',
      noFiles: 'Sin ficheros: añade repositorios al proyecto o activa un tipo de fichero.',
      preview: 'Vista previa',
      level: 'Nivel',
      file: 'Fichero',
      status: 'Estado',
      levels: { workspace: 'Workspace', repo: 'Repositorio', 'workspace+repo': 'Workspace + repo' },
      statuses: { missing: 'Falta', current: 'Al día', outdated: 'Desactualizado', modified: 'Editado a mano', stale: 'Ya no necesario', broken: 'Marcadores dañados' },
      actions: { written: 'escrito', removed: 'eliminado', skipped: 'conservado (editado)', failed: 'falló', none: 'sin cambios' },
      result: (w, s, f) => `${w} escritos, ${s} conservados (editados a mano), ${f} con error`,
      autoSynced: (n) => `Harness de agentes resincronizado en ${n} proyecto(s)`,
      reloadHint: 'Copilot lee estos ficheros al empezar un chat: abre un chat nuevo tras sincronizar.',
    },
    projects: {
      title: 'Proyectos',
      description: 'Un proyecto agrupa repositorios con las bases de datos, hosts SSH, reglas y memoria que sus agentes pueden usar.',
      newBtn: 'Nuevo proyecto',
      emptyTitle: 'Aún no hay proyectos',
      emptyDesc: 'Crea un proyecto para dar a los agentes de un conjunto de repositorios sus propias bases de datos, hosts, reglas y memoria.',
      select: 'Selecciona un proyecto.',
      tabOverview: 'Resumen',
      tabResources: 'Recursos',
      tabMemory: 'Memoria',
      tabRules: 'Reglas',
      tabAgent: 'Conectar agente',
      useContext: 'Usar este contexto',
      currentContext: 'Contexto actual',
      name: 'Nombre',
      descriptionLabel: 'Descripción',
      repos: 'Repositorios',
      reposHint: 'Carpetas cuyos agentes pertenecen a este proyecto. Una carpeta solo puede pertenecer a un proyecto.',
      addRepo: 'Añadir',
      browse: 'Examinar…',
      removeRepo: 'Quitar repositorio',
      repoPlaceholder: '/ruta/absoluta/al/repo',
      noRepos: 'Aún no hay repositorios.',
      save: 'Guardar cambios',
      saving: 'Guardando…',
      saved: 'Proyecto guardado.',
      delete: 'Eliminar proyecto',
      deleteConfirm: 'El proyecto, sus vínculos y su capa de memoria dejarán de estar disponibles para los agentes. Los recursos y repositorios no se eliminan.',
      nameRequired: 'El nombre es obligatorio.',
      overlapHint: 'Una de estas carpetas ya forma parte de otro proyecto.',
      sees: 'Lo que ven los agentes aquí',
      seesGlobal: 'global',
      seesDb: 'Bases de datos',
      seesDefault: 'Base de datos por defecto',
      seesSsh: 'Hosts SSH',
      seesRules: 'Reglas del proyecto',
      seesMemory: 'Capas de memoria',
      none: 'ninguno',
      resDbTitle: 'Bases de datos',
      resDbHint: 'Vincula las conexiones que los agentes pueden usar en este proyecto.',
      resSshTitle: 'Hosts SSH',
      resSshHint: 'Vincula los hosts a los que los agentes pueden llegar desde este proyecto. Además deben estar expuestos y tener la clave de host confiada.',
      alwaysVisible: 'Global · siempre visible',
      linked: 'Vinculado',
      defaultDb: 'Base de datos por defecto',
      defaultDbHint: 'La usan los agentes de este proyecto. Sin ella se usa la conexión activa global si es visible.',
      defaultAuto: 'Conexión activa global',
      noDbs: 'Aún no hay conexiones de base de datos.',
      noSsh: 'Aún no hay hosts SSH.',
      sshNotExposed: 'no expuesto a agentes',
      sshUntrusted: 'clave de host no confiada',
      memoryHint: 'Conocimiento compartido por todos los repositorios de este proyecto.',
      rulesHint: 'Reglas que solo aplican a este proyecto.',
      agentTitle: 'Conectar un agente',
      agentDesc: 'Configura un cliente de agente para este proyecto. Se inicia en la carpeta del proyecto, por lo que ve este proyecto.',
      agentFolder: (p) => `Carpeta de trabajo: ${p}`,
      agentPickRoot: 'Repositorio a abrir',
      agentOtherFolder: 'Elegir otra carpeta…',
      agentNoRepos: 'Añade primero un repositorio, o elige una carpeta al configurar.',
      wizardTitle: 'Nuevo proyecto',
      stepBasics: 'Datos básicos',
      stepRepos: 'Repositorios',
      stepResources: 'Recursos',
      create: 'Crear proyecto',
      skipResources: 'Puedes vincular recursos más tarde desde la pestaña Recursos.',
      memoryLayers: 'repo, proyecto, global',
    },
    memory: {
      tabGlobal: 'Global',
      tabProposals: (n) => (n > 0 ? `Propuestas (${n})` : 'Propuestas'),
      tabRepos: 'Repositorios',
      globalHint: 'Conocimiento que ven todos los agentes, en cualquier proyecto.',
      reposHint: 'Explora la memoria de cualquier repositorio registrado.',
      repoPicker: 'Repositorio',
      noRepoInProject: 'Este proyecto no tiene repositorios. Añade uno para explorar la memoria del repositorio.',
      layerInherited: 'Heredada',
      layerRepo: 'Repo',
      layerProject: 'Proyecto',
      layerGlobal: 'Global',
      contextMismatch: 'Este repositorio no corresponde al proyecto seleccionado. Revisa las carpetas del proyecto.',
      inheritedHint: 'Gana la capa más cercana cuando dos entradas comparten clave de tema. Selecciona la capa de origen para editar.',
      selectRepo: 'Selecciona un repositorio.',
      noProjectLayer: 'Selecciona un proyecto para explorar su memoria.',
      promoteProject: 'Promover a proyecto',
      promoteGlobal: 'Promover a global',
      promoteConfirmProject: '¿Copiar esta entrada a la capa de proyecto y eliminarla aquí (borrado lógico)?',
      promoteConfirmGlobal: '¿Copiar esta entrada a la capa global y eliminarla aquí (borrado lógico)? Todos los agentes la verán.',
      promoted: 'Promovida.',
      proposalsTitle: 'Propuestas globales',
      proposalsDesc: 'Los agentes no pueden escribir directamente en la memoria global. Revisa lo que proponen antes de que lo vean todos.',
      approve: 'Aprobar',
      reject: 'Rechazar',
      rejectTitle: 'Rechazar propuesta',
      rejectConfirm: 'La propuesta se eliminará.',
      noProposals: 'No hay propuestas pendientes.',
      layerBadge: 'Capa',
      projectLayerOf: (name) => `Memoria del proyecto: ${name}`,
    },
    overview: {
      contextTitle: (name) => `Lo que ven los agentes en ${name}`,
      seesTitle: 'Vista del agente',
      stepProject: 'Crear un proyecto',
      stepProjectHint: 'Opcional: da a un conjunto de repositorios sus propias bases de datos, hosts, reglas y memoria.',
      stepProjectAction: 'Nuevo proyecto',
      switchTo: 'Abrir proyecto',
    },
  },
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
    stepAgentHint: `Registra ${__APP_NAME__} en tu cliente de IA (Claude, VS Code, Cursor...).`,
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
  trace: {
    timeline: 'Cronología de MCP',
    legacy: 'Auditoría anterior',
    description: 'Consulta los intercambios MCP sin datos sensibles. Solo se agrupan las sesiones registradas; las solicitudes HTTP sin estado aparecen por separado.',
    filters: 'Filtrar actividad de MCP', applyFilters: 'Aplicar filtros',
    agent: 'Agente', project: 'Proyecto', tool: 'Herramienta', outcome: 'Resultado', from: 'Fecha inicial', until: 'Fecha final (inclusive)',
    outcomes: { success: 'Correcto', error: 'Error', blocked: 'Bloqueado', cancelled: 'Cancelado', notification: 'Notificación' },
    invalidDates: 'Introduce un intervalo de fechas válido.',
    listFailed: 'No se pudo cargar la actividad de MCP. Inténtalo de nuevo.',
    detailFailed: 'No se pudo cargar este intercambio. Es posible que haya caducado. Ciérralo y vuelve a abrirlo para reintentar.',
    verifyFailed: 'No se pudo verificar la integridad de los registros de MCP.',
    empty: 'Ningún intercambio MCP coincide con estos filtros.', older: 'Cargar intercambios anteriores',
    session: 'Sesión', unknownAgent: 'Agente no identificado', unknownMethod: 'Método no registrado', method: 'Método', target: 'Recurso', duration: 'Duración',
    request: 'Solicitud sin datos sensibles', response: 'Respuesta sin datos sensibles', noSnapshot: 'No se guardó una captura.',
    verified: (entries) => `Integridad verificada: ${entries} ${entries === 1 ? 'intercambio conservado' : 'intercambios conservados'}.`,
    compliance: {
      title: 'Cumplimiento al inicio de sesión',
      description: 'Se deriva solo de las llamadas MCP de DBridge registradas en cada sesión: si hardening_get_rules y mem_context se completaron con éxito antes de la primera llamada a otra herramienta. No observa otras acciones del IDE.',
      empty: 'Aún no hay sesiones MCP registradas.', loadFailed: 'No se pudo cargar el cumplimiento de sesión.',
      session: 'Sesión', agent: 'Agente', started: 'Inicio', status: 'Estado',
      hardeningRules: 'hardening_get_rules', memContext: 'mem_context', firstOtherTool: 'Primera otra herramienta', none: 'Ninguna',
      statuses: { observed: 'Observado', not_observed: 'No observado', insufficient: 'Evidencia insuficiente' },
      toolStates: { success: 'Antes de otras herramientas', late: 'Después de otra herramienta', failed: 'Falló', missing: 'No se llamó' },
    },
    retention: {
      title: 'Retención de registros de MCP',
      description: `${__APP_NAME__} conserva los intercambios MCP durante 30 días de forma predeterminada. Los intercambios más antiguos se eliminan automáticamente. Esta opción se aplica a los registros de escritorio y stdio, no al historial de auditoría anterior.`,
      days: 'Retención (días)', decreaseWarning: 'Reducir la retención puede eliminar de forma permanente los intercambios MCP más antiguos.',
      loadFailed: 'No se pudo cargar la configuración de retención.', saveFailed: 'No se pudo guardar la configuración de retención.', saved: 'Se guardó la configuración de retención.',
    },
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
