export namespace codeintel {
	
	export class FileEntry {
	    path: string;
	    directory?: boolean;
	    files?: number;
	    declarations?: number;
	    omitted?: string;
	    partial?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.directory = source["directory"];
	        this.files = source["files"];
	        this.declarations = source["declarations"];
	        this.omitted = source["omitted"];
	        this.partial = source["partial"];
	    }
	}
	export class SkippedSource {
	    path: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new SkippedSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.reason = source["reason"];
	    }
	}

}

export namespace coderepo {
	
	export class Declaration {
	    path: string;
	    line: number;
	    column: number;
	    name: string;
	    kind: string;
	    language: string;
	    startLine: number;
	    endLine: number;
	    version: string;
	
	    static createFrom(source: any = {}) {
	        return new Declaration(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.line = source["line"];
	        this.column = source["column"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.language = source["language"];
	        this.startLine = source["startLine"];
	        this.endLine = source["endLine"];
	        this.version = source["version"];
	    }
	}
	export class Use {
	    path: string;
	    line: number;
	    column: number;
	    name: string;
	    kind: string;
	    depth?: number;
	    from?: Declaration;
	    target?: Declaration;
	
	    static createFrom(source: any = {}) {
	        return new Use(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.line = source["line"];
	        this.column = source["column"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.depth = source["depth"];
	        this.from = this.convertValues(source["from"], Declaration);
	        this.target = this.convertValues(source["target"], Declaration);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Detail {
	    refreshedAt: string;
	    stale: boolean;
	    incomplete: boolean;
	    omittedCount: number;
	    partialCount: number;
	    declaration: Declaration;
	    source?: string;
	    sourceTruncated?: boolean;
	    references: Use[];
	    unprovenReferences: Use[];
	    callers: Use[];
	    unprovenCallers: Use[];
	    calls: Use[];
	    unresolvedCalls: Use[];
	    impact: Use[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Detail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.refreshedAt = source["refreshedAt"];
	        this.stale = source["stale"];
	        this.incomplete = source["incomplete"];
	        this.omittedCount = source["omittedCount"];
	        this.partialCount = source["partialCount"];
	        this.declaration = this.convertValues(source["declaration"], Declaration);
	        this.source = source["source"];
	        this.sourceTruncated = source["sourceTruncated"];
	        this.references = this.convertValues(source["references"], Use);
	        this.unprovenReferences = this.convertValues(source["unprovenReferences"], Use);
	        this.callers = this.convertValues(source["callers"], Use);
	        this.unprovenCallers = this.convertValues(source["unprovenCallers"], Use);
	        this.calls = this.convertValues(source["calls"], Use);
	        this.unresolvedCalls = this.convertValues(source["unresolvedCalls"], Use);
	        this.impact = this.convertValues(source["impact"], Use);
	        this.truncated = source["truncated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Listing {
	    refreshedAt: string;
	    stale: boolean;
	    incomplete: boolean;
	    omittedCount: number;
	    partialCount: number;
	    folder: string;
	    entries: codeintel.FileEntry[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Listing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.refreshedAt = source["refreshedAt"];
	        this.stale = source["stale"];
	        this.incomplete = source["incomplete"];
	        this.omittedCount = source["omittedCount"];
	        this.partialCount = source["partialCount"];
	        this.folder = source["folder"];
	        this.entries = this.convertValues(source["entries"], codeintel.FileEntry);
	        this.truncated = source["truncated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SourcedDeclaration {
	    declaration: Declaration;
	    source?: string;
	    sourceTruncated?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SourcedDeclaration(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.declaration = this.convertValues(source["declaration"], Declaration);
	        this.source = source["source"];
	        this.sourceTruncated = source["sourceTruncated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Results {
	    refreshedAt: string;
	    stale: boolean;
	    incomplete: boolean;
	    omittedCount: number;
	    partialCount: number;
	    declarations: SourcedDeclaration[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Results(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.refreshedAt = source["refreshedAt"];
	        this.stale = source["stale"];
	        this.incomplete = source["incomplete"];
	        this.omittedCount = source["omittedCount"];
	        this.partialCount = source["partialCount"];
	        this.declarations = this.convertValues(source["declarations"], SourcedDeclaration);
	        this.truncated = source["truncated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Status {
	    refreshedAt: string;
	    stale: boolean;
	    incomplete: boolean;
	    omittedCount: number;
	    partialCount: number;
	    root: string;
	    durationMs: number;
	    files: number;
	    declarations: number;
	    references: number;
	    omissions: codeintel.SkippedSource[];
	    partial: string[];
	    failure?: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.refreshedAt = source["refreshedAt"];
	        this.stale = source["stale"];
	        this.incomplete = source["incomplete"];
	        this.omittedCount = source["omittedCount"];
	        this.partialCount = source["partialCount"];
	        this.root = source["root"];
	        this.durationMs = source["durationMs"];
	        this.files = source["files"];
	        this.declarations = source["declarations"];
	        this.references = source["references"];
	        this.omissions = this.convertValues(source["omissions"], codeintel.SkippedSource);
	        this.partial = source["partial"];
	        this.failure = source["failure"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace hardening {
	
	export class RuleCheck {
	    kind: string;
	    glob?: string;
	    regex?: string;
	    argv?: string[];
	
	    static createFrom(source: any = {}) {
	        return new RuleCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.glob = source["glob"];
	        this.regex = source["regex"];
	        this.argv = source["argv"];
	    }
	}
	export class Rule {
	    id: string;
	    key: string;
	    scope: string;
	    workspaceId: string;
	    path: string;
	    title: string;
	    content: string;
	    category: string;
	    severity: string;
	    priority: number;
	    enabled: boolean;
	    tags: string[];
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    check?: RuleCheck;
	
	    static createFrom(source: any = {}) {
	        return new Rule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.key = source["key"];
	        this.scope = source["scope"];
	        this.workspaceId = source["workspaceId"];
	        this.path = source["path"];
	        this.title = source["title"];
	        this.content = source["content"];
	        this.category = source["category"];
	        this.severity = source["severity"];
	        this.priority = source["priority"];
	        this.enabled = source["enabled"];
	        this.tags = source["tags"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.check = this.convertValues(source["check"], RuleCheck);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class EffectiveRule {
	    rule: Rule;
	    source: string;
	    overrides: string[];
	
	    static createFrom(source: any = {}) {
	        return new EffectiveRule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rule = this.convertValues(source["rule"], Rule);
	        this.source = source["source"];
	        this.overrides = source["overrides"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Workspace {
	    id: string;
	    name: string;
	    description: string;
	    roots: string[];
	    connectionIds: string[];
	    sshProfileIds: string[];
	    defaultConnectionId: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Workspace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.roots = source["roots"];
	        this.connectionIds = source["connectionIds"];
	        this.sshProfileIds = source["sshProfileIds"];
	        this.defaultConnectionId = source["defaultConnectionId"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Effective {
	    path: string;
	    workspaces: Workspace[];
	    rules: EffectiveRule[];
	    // Go type: time
	    generatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Effective(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.workspaces = this.convertValues(source["workspaces"], Workspace);
	        this.rules = this.convertValues(source["rules"], EffectiveRule);
	        this.generatedAt = this.convertValues(source["generatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ImportResult {
	    workspaces: number;
	    rules: number;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspaces = source["workspaces"];
	        this.rules = source["rules"];
	        this.path = source["path"];
	    }
	}
	
	
	export class RuleFilter {
	    scope: string;
	    workspaceId: string;
	    path: string;
	    query: string;
	    includeDisabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RuleFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scope = source["scope"];
	        this.workspaceId = source["workspaceId"];
	        this.path = source["path"];
	        this.query = source["query"];
	        this.includeDisabled = source["includeDisabled"];
	    }
	}

}

export namespace harness {
	
	export class RoleConfig {
	    enabled: boolean;
	    models: string[];
	    effort: string;
	
	    static createFrom(source: any = {}) {
	        return new RoleConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.models = source["models"];
	        this.effort = source["effort"];
	    }
	}
	export class AgentRoles {
	    orchestrator: RoleConfig;
	    explorer: RoleConfig;
	    implementer: RoleConfig;
	    verifier: RoleConfig;
	    reviewer: RoleConfig;
	
	    static createFrom(source: any = {}) {
	        return new AgentRoles(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.orchestrator = this.convertValues(source["orchestrator"], RoleConfig);
	        this.explorer = this.convertValues(source["explorer"], RoleConfig);
	        this.implementer = this.convertValues(source["implementer"], RoleConfig);
	        this.verifier = this.convertValues(source["verifier"], RoleConfig);
	        this.reviewer = this.convertValues(source["reviewer"], RoleConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FileStatus {
	    path: string;
	    kind: string;
	    level: string;
	    repo: string;
	    status: string;
	    action?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new FileStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.kind = source["kind"];
	        this.level = source["level"];
	        this.repo = source["repo"];
	        this.status = source["status"];
	        this.action = source["action"];
	        this.error = source["error"];
	    }
	}
	export class Methodology {
	    odd: boolean;
	    testFirst: boolean;
	    memory: boolean;
	    closeReport: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Methodology(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.odd = source["odd"];
	        this.testFirst = source["testFirst"];
	        this.memory = source["memory"];
	        this.closeReport = source["closeReport"];
	    }
	}
	
	export class Targets {
	    copilotInstructions: boolean;
	    agentsMd: boolean;
	    repoInstructions: boolean;
	    agents: boolean;
	    copilotHook: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Targets(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.copilotInstructions = source["copilotInstructions"];
	        this.agentsMd = source["agentsMd"];
	        this.repoInstructions = source["repoInstructions"];
	        this.agents = source["agents"];
	        this.copilotHook = source["copilotHook"];
	    }
	}
	export class Settings {
	    enabled: boolean;
	    autoSync: boolean;
	    embedMustRules: boolean;
	    localOnly: boolean;
	    targets: Targets;
	    methodology: Methodology;
	    agents: AgentRoles;
	    exemption: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.autoSync = source["autoSync"];
	        this.embedMustRules = source["embedMustRules"];
	        this.localOnly = source["localOnly"];
	        this.targets = this.convertValues(source["targets"], Targets);
	        this.methodology = this.convertValues(source["methodology"], Methodology);
	        this.agents = this.convertValues(source["agents"], AgentRoles);
	        this.exemption = source["exemption"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class CodeRepositorySelection {
	    id: number;
	    root: string;
	
	    static createFrom(source: any = {}) {
	        return new CodeRepositorySelection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.root = source["root"];
	    }
	}
	export class HarnessProjectStatus {
	    settings: harness.Settings;
	    files: harness.FileStatus[];
	
	    static createFrom(source: any = {}) {
	        return new HarnessProjectStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.settings = this.convertValues(source["settings"], harness.Settings);
	        this.files = this.convertValues(source["files"], harness.FileStatus);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MemoryChainInfo {
	    path: string;
	    // Go type: memory
	    repo?: any;
	    project?: hardening.Workspace;
	    levels: string[];
	
	    static createFrom(source: any = {}) {
	        return new MemoryChainInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.repo = this.convertValues(source["repo"], null);
	        this.project = this.convertValues(source["project"], hardening.Workspace);
	        this.levels = source["levels"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MemoryLayerRef {
	    level: string;
	    path: string;
	    projectId: string;
	
	    static createFrom(source: any = {}) {
	        return new MemoryLayerRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.path = source["path"];
	        this.projectId = source["projectId"];
	    }
	}

}

export namespace memlayers {
	
	export class Item {
	    id: number;
	    sessionId: string;
	    type: string;
	    title: string;
	    content: string;
	    scope: string;
	    status: string;
	    topicKey: string;
	    revisionCount: number;
	    duplicateCount: number;
	    pinned: boolean;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    // Go type: time
	    lastSeenAt: any;
	    // Go type: time
	    deletedAt?: any;
	    layer: string;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sessionId = source["sessionId"];
	        this.type = source["type"];
	        this.title = source["title"];
	        this.content = source["content"];
	        this.scope = source["scope"];
	        this.status = source["status"];
	        this.topicKey = source["topicKey"];
	        this.revisionCount = source["revisionCount"];
	        this.duplicateCount = source["duplicateCount"];
	        this.pinned = source["pinned"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.lastSeenAt = this.convertValues(source["lastSeenAt"], null);
	        this.deletedAt = this.convertValues(source["deletedAt"], null);
	        this.layer = source["layer"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace memory {
	
	export class Candidate {
	    relationId: string;
	    observationId: number;
	    title: string;
	    type: string;
	    topicKey: string;
	
	    static createFrom(source: any = {}) {
	        return new Candidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relationId = source["relationId"];
	        this.observationId = source["observationId"];
	        this.title = source["title"];
	        this.type = source["type"];
	        this.topicKey = source["topicKey"];
	    }
	}
	export class ListInput {
	    query: string;
	    type: string;
	    scope: string;
	    includeDeleted: boolean;
	    status: string;
	    limit: number;
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new ListInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.type = source["type"];
	        this.scope = source["scope"];
	        this.includeDeleted = source["includeDeleted"];
	        this.status = source["status"];
	        this.limit = source["limit"];
	        this.offset = source["offset"];
	    }
	}
	export class Observation {
	    id: number;
	    sessionId: string;
	    type: string;
	    title: string;
	    content: string;
	    scope: string;
	    status: string;
	    topicKey: string;
	    revisionCount: number;
	    duplicateCount: number;
	    pinned: boolean;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    // Go type: time
	    lastSeenAt: any;
	    // Go type: time
	    deletedAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new Observation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sessionId = source["sessionId"];
	        this.type = source["type"];
	        this.title = source["title"];
	        this.content = source["content"];
	        this.scope = source["scope"];
	        this.status = source["status"];
	        this.topicKey = source["topicKey"];
	        this.revisionCount = source["revisionCount"];
	        this.duplicateCount = source["duplicateCount"];
	        this.pinned = source["pinned"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.lastSeenAt = this.convertValues(source["lastSeenAt"], null);
	        this.deletedAt = this.convertValues(source["deletedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Relation {
	    id: string;
	    sourceId: number;
	    targetId: number;
	    sourceTitle: string;
	    targetTitle: string;
	    relation: string;
	    status: string;
	    reasoning: string;
	    confidence: number;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    judgedAt?: any;
	
	    static createFrom(source: any = {}) {
	        return new Relation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.sourceId = source["sourceId"];
	        this.targetId = source["targetId"];
	        this.sourceTitle = source["sourceTitle"];
	        this.targetTitle = source["targetTitle"];
	        this.relation = source["relation"];
	        this.status = source["status"];
	        this.reasoning = source["reasoning"];
	        this.confidence = source["confidence"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.judgedAt = this.convertValues(source["judgedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Version {
	    version: number;
	    title: string;
	    content: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Version(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.title = source["title"];
	        this.content = source["content"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ObservationDetail {
	    observation: Observation;
	    versions: Version[];
	    relations: Relation[];
	
	    static createFrom(source: any = {}) {
	        return new ObservationDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.observation = this.convertValues(source["observation"], Observation);
	        this.versions = this.convertValues(source["versions"], Version);
	        this.relations = this.convertValues(source["relations"], Relation);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProjectInfo {
	    root: string;
	    name: string;
	    dbPath: string;
	    // Go type: time
	    lastOpenedAt: any;
	    exists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProjectInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = source["root"];
	        this.name = source["name"];
	        this.dbPath = source["dbPath"];
	        this.lastOpenedAt = this.convertValues(source["lastOpenedAt"], null);
	        this.exists = source["exists"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class SaveInput {
	    sessionId: string;
	    type: string;
	    title: string;
	    content: string;
	    scope: string;
	    topicKey: string;
	    proposed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SaveInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.type = source["type"];
	        this.title = source["title"];
	        this.content = source["content"];
	        this.scope = source["scope"];
	        this.topicKey = source["topicKey"];
	        this.proposed = source["proposed"];
	    }
	}
	export class SaveResult {
	    observation: Observation;
	    action: string;
	    candidates: Candidate[];
	    candidateStatus: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.observation = this.convertValues(source["observation"], Observation);
	        this.action = source["action"];
	        this.candidates = this.convertValues(source["candidates"], Candidate);
	        this.candidateStatus = source["candidateStatus"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Session {
	    id: string;
	    directory: string;
	    summary: string;
	    // Go type: time
	    startedAt: any;
	    // Go type: time
	    endedAt?: any;
	    observations: number;
	
	    static createFrom(source: any = {}) {
	        return new Session(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.directory = source["directory"];
	        this.summary = source["summary"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.endedAt = this.convertValues(source["endedAt"], null);
	        this.observations = source["observations"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Stats {
	    observations: number;
	    proposed: number;
	    deleted: number;
	    sessions: number;
	    openSessions: number;
	    pendingRelations: number;
	    prompts: number;
	    byType: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.observations = source["observations"];
	        this.proposed = source["proposed"];
	        this.deleted = source["deleted"];
	        this.sessions = source["sessions"];
	        this.openSessions = source["openSessions"];
	        this.pendingRelations = source["pendingRelations"];
	        this.prompts = source["prompts"];
	        this.byType = source["byType"];
	    }
	}
	export class UpdateInput {
	    title: string;
	    content: string;
	    type: string;
	    topicKey: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.content = source["content"];
	        this.type = source["type"];
	        this.topicKey = source["topicKey"];
	    }
	}

}

export namespace models {
	
	export class AuditLogEntry {
	    id: string;
	    // Go type: time
	    timestamp: any;
	    clientInfo: string;
	    toolName: string;
	    kind?: string;
	    target?: string;
	    query: string;
	    allowed: boolean;
	    reason: string;
	    executionMs: number;
	    error?: string;
	    exitCode?: number;
	    outputBytes?: number;
	    outputSha256?: string;
	    sessionId?: string;
	    seq?: number;
	    prevHash?: string;
	    hash?: string;
	
	    static createFrom(source: any = {}) {
	        return new AuditLogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.clientInfo = source["clientInfo"];
	        this.toolName = source["toolName"];
	        this.kind = source["kind"];
	        this.target = source["target"];
	        this.query = source["query"];
	        this.allowed = source["allowed"];
	        this.reason = source["reason"];
	        this.executionMs = source["executionMs"];
	        this.error = source["error"];
	        this.exitCode = source["exitCode"];
	        this.outputBytes = source["outputBytes"];
	        this.outputSha256 = source["outputSha256"];
	        this.sessionId = source["sessionId"];
	        this.seq = source["seq"];
	        this.prevHash = source["prevHash"];
	        this.hash = source["hash"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AuditVerification {
	    ok: boolean;
	    entries: number;
	    sessions: number;
	    files: string[];
	    problems: string[];
	    // Go type: time
	    verifiedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AuditVerification(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.entries = source["entries"];
	        this.sessions = source["sessions"];
	        this.files = source["files"];
	        this.problems = source["problems"];
	        this.verifiedAt = this.convertValues(source["verifiedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ColumnInfo {
	    name: string;
	    dataType: string;
	    dataLength: number;
	    nullable: boolean;
	    isPrimaryKey: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ColumnInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.dataType = source["dataType"];
	        this.dataLength = source["dataLength"];
	        this.nullable = source["nullable"];
	        this.isPrimaryKey = source["isPrimaryKey"];
	    }
	}
	export class ConnectionProfile {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    serviceName: string;
	    sid: string;
	    isSid: boolean;
	    username: string;
	    password: string;
	    ssl: boolean;
	    walletPath: string;
	    global: boolean;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new ConnectionProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.serviceName = source["serviceName"];
	        this.sid = source["sid"];
	        this.isSid = source["isSid"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.ssl = source["ssl"];
	        this.walletPath = source["walletPath"];
	        this.global = source["global"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConnectionTestResult {
	    success: boolean;
	    message: string;
	    serverVersion: string;
	    latencyMs: number;
	
	    static createFrom(source: any = {}) {
	        return new ConnectionTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.serverVersion = source["serverVersion"];
	        this.latencyMs = source["latencyMs"];
	    }
	}
	export class MCPClientTarget {
	    id: string;
	    name: string;
	    description: string;
	    configPath: string;
	    format: string;
	    detected: boolean;
	    configured: boolean;
	    workspace: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MCPClientTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.configPath = source["configPath"];
	        this.format = source["format"];
	        this.detected = source["detected"];
	        this.configured = source["configured"];
	        this.workspace = source["workspace"];
	    }
	}
	export class MCPServerStatus {
	    running: boolean;
	    port: number;
	    sseUrl: string;
	    httpUrl: string;
	    activeConnectionId: string;
	    activeConnectionName: string;
	    totalRequests: number;
	    blockedRequests: number;
	    bindAddress: string;
	    authRequired: boolean;
	    sshHostsEnabled: number;
	
	    static createFrom(source: any = {}) {
	        return new MCPServerStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.port = source["port"];
	        this.sseUrl = source["sseUrl"];
	        this.httpUrl = source["httpUrl"];
	        this.activeConnectionId = source["activeConnectionId"];
	        this.activeConnectionName = source["activeConnectionName"];
	        this.totalRequests = source["totalRequests"];
	        this.blockedRequests = source["blockedRequests"];
	        this.bindAddress = source["bindAddress"];
	        this.authRequired = source["authRequired"];
	        this.sshHostsEnabled = source["sshHostsEnabled"];
	    }
	}
	export class PLSQLResult {
	    success: boolean;
	    output: string[];
	    rowsAffected: number;
	    executionMs: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PLSQLResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.output = source["output"];
	        this.rowsAffected = source["rowsAffected"];
	        this.executionMs = source["executionMs"];
	        this.error = source["error"];
	    }
	}
	export class QueryResult {
	    columns: string[];
	    rows: any[];
	    rowCount: number;
	    executionMs: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new QueryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = source["columns"];
	        this.rows = source["rows"];
	        this.rowCount = source["rowCount"];
	        this.executionMs = source["executionMs"];
	        this.error = source["error"];
	    }
	}
	export class SSHPolicy {
	    mode: string;
	    allowedCommands: string[];
	    deniedPatterns: string[];
	    allowFileRead: boolean;
	    timeoutSeconds: number;
	    maxOutputKb: number;
	    maxCommandsPerMinute: number;
	    allowFileWrite: boolean;
	    allowFileTransfer: boolean;
	    remoteRoots: string[];
	    maxTransferMb: number;
	    transferTimeoutSeconds: number;
	
	    static createFrom(source: any = {}) {
	        return new SSHPolicy(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.allowedCommands = source["allowedCommands"];
	        this.deniedPatterns = source["deniedPatterns"];
	        this.allowFileRead = source["allowFileRead"];
	        this.timeoutSeconds = source["timeoutSeconds"];
	        this.maxOutputKb = source["maxOutputKb"];
	        this.maxCommandsPerMinute = source["maxCommandsPerMinute"];
	        this.allowFileWrite = source["allowFileWrite"];
	        this.allowFileTransfer = source["allowFileTransfer"];
	        this.remoteRoots = source["remoteRoots"];
	        this.maxTransferMb = source["maxTransferMb"];
	        this.transferTimeoutSeconds = source["transferTimeoutSeconds"];
	    }
	}
	export class SSHProfile {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    username: string;
	    authMethod: string;
	    password?: string;
	    privateKey?: string;
	    keyPassphrase?: string;
	    stagedKeyToken?: string;
	    hasPassword: boolean;
	    hasPrivateKey: boolean;
	    hasPassphrase: boolean;
	    keyFileName: string;
	    keyFormat: string;
	    keyType: string;
	    publicKeySha256: string;
	    clearPassphrase?: boolean;
	    hostKeyFingerprint: string;
	    hostKeyAlgorithm: string;
	    // Go type: time
	    hostKeyTrustedAt?: any;
	    mcpEnabled: boolean;
	    global: boolean;
	    description: string;
	    policy: SSHPolicy;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new SSHProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.authMethod = source["authMethod"];
	        this.password = source["password"];
	        this.privateKey = source["privateKey"];
	        this.keyPassphrase = source["keyPassphrase"];
	        this.stagedKeyToken = source["stagedKeyToken"];
	        this.hasPassword = source["hasPassword"];
	        this.hasPrivateKey = source["hasPrivateKey"];
	        this.hasPassphrase = source["hasPassphrase"];
	        this.keyFileName = source["keyFileName"];
	        this.keyFormat = source["keyFormat"];
	        this.keyType = source["keyType"];
	        this.publicKeySha256 = source["publicKeySha256"];
	        this.clearPassphrase = source["clearPassphrase"];
	        this.hostKeyFingerprint = source["hostKeyFingerprint"];
	        this.hostKeyAlgorithm = source["hostKeyAlgorithm"];
	        this.hostKeyTrustedAt = this.convertValues(source["hostKeyTrustedAt"], null);
	        this.mcpEnabled = source["mcpEnabled"];
	        this.global = source["global"];
	        this.description = source["description"];
	        this.policy = this.convertValues(source["policy"], SSHPolicy);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SSHTestResult {
	    success: boolean;
	    message: string;
	    latencyMs: number;
	    serverVersion: string;
	    hostKeyFingerprint: string;
	    hostKeyAlgorithm: string;
	    hostKeyStatus: string;
	    knownHostsMatch: boolean;
	    authenticated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SSHTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.latencyMs = source["latencyMs"];
	        this.serverVersion = source["serverVersion"];
	        this.hostKeyFingerprint = source["hostKeyFingerprint"];
	        this.hostKeyAlgorithm = source["hostKeyAlgorithm"];
	        this.hostKeyStatus = source["hostKeyStatus"];
	        this.knownHostsMatch = source["knownHostsMatch"];
	        this.authenticated = source["authenticated"];
	    }
	}
	export class SchemaInfo {
	    tables: string[];
	    views: string[];
	    procedures: string[];
	
	    static createFrom(source: any = {}) {
	        return new SchemaInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tables = source["tables"];
	        this.views = source["views"];
	        this.procedures = source["procedures"];
	    }
	}
	export class SecurityPolicy {
	    mode: string;
	    blockedKeywords: string[];
	    allowPlsql: boolean;
	    maxRows: number;
	
	    static createFrom(source: any = {}) {
	        return new SecurityPolicy(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.blockedKeywords = source["blockedKeywords"];
	        this.allowPlsql = source["allowPlsql"];
	        this.maxRows = source["maxRows"];
	    }
	}
	export class SessionCompliance {
	    sessionId: string;
	    agent: string;
	    transport: string;
	    startedAt: number;
	    lastAt: number;
	    status: string;
	    hardeningRules: string;
	    memContext: string;
	    firstOtherTool: string;
	    firstOtherAt: number;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new SessionCompliance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.agent = source["agent"];
	        this.transport = source["transport"];
	        this.startedAt = source["startedAt"];
	        this.lastAt = source["lastAt"];
	        this.status = source["status"];
	        this.hardeningRules = source["hardeningRules"];
	        this.memContext = source["memContext"];
	        this.firstOtherTool = source["firstOtherTool"];
	        this.firstOtherAt = source["firstOtherAt"];
	        this.reason = source["reason"];
	    }
	}
	export class StagedSSHKey {
	    token: string;
	    fileName: string;
	    format: string;
	    encrypted: boolean;
	    keyType: string;
	    publicKeySha256: string;
	
	    static createFrom(source: any = {}) {
	        return new StagedSSHKey(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.token = source["token"];
	        this.fileName = source["fileName"];
	        this.format = source["format"];
	        this.encrypted = source["encrypted"];
	        this.keyType = source["keyType"];
	        this.publicKeySha256 = source["publicKeySha256"];
	    }
	}
	export class TNSEntry {
	    alias: string;
	    host: string;
	    port: number;
	    protocol: string;
	    serviceName: string;
	    sid: string;
	    isSid: boolean;
	    ssl: boolean;
	    raw: string;
	
	    static createFrom(source: any = {}) {
	        return new TNSEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.alias = source["alias"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.protocol = source["protocol"];
	        this.serviceName = source["serviceName"];
	        this.sid = source["sid"];
	        this.isSid = source["isSid"];
	        this.ssl = source["ssl"];
	        this.raw = source["raw"];
	    }
	}
	export class TraceEntry {
	    id: number;
	    timestamp: number;
	    sessionId: string;
	    agent: string;
	    transport: string;
	    method: string;
	    tool: string;
	    project: string;
	    repo: string;
	    target: string;
	    outcome: string;
	    durationMs: number;
	    request: string;
	    response: string;
	
	    static createFrom(source: any = {}) {
	        return new TraceEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.sessionId = source["sessionId"];
	        this.agent = source["agent"];
	        this.transport = source["transport"];
	        this.method = source["method"];
	        this.tool = source["tool"];
	        this.project = source["project"];
	        this.repo = source["repo"];
	        this.target = source["target"];
	        this.outcome = source["outcome"];
	        this.durationMs = source["durationMs"];
	        this.request = source["request"];
	        this.response = source["response"];
	    }
	}
	export class TraceFilter {
	    beforeId: number;
	    from: number;
	    until: number;
	    agent: string;
	    project: string;
	    tool: string;
	    outcome: string;
	
	    static createFrom(source: any = {}) {
	        return new TraceFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.beforeId = source["beforeId"];
	        this.from = source["from"];
	        this.until = source["until"];
	        this.agent = source["agent"];
	        this.project = source["project"];
	        this.tool = source["tool"];
	        this.outcome = source["outcome"];
	    }
	}

}

export namespace repocheck {
	
	export class HookStatus {
	    repository: string;
	    state: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new HookStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repository = source["repository"];
	        this.state = source["state"];
	        this.message = source["message"];
	    }
	}

}

export namespace sshbridge {
	
	export class RemoteFile {
	    name: string;
	    path: string;
	    mode: string;
	    linkTarget?: string;
	    size: number;
	    isDir: boolean;
	    isLink: boolean;
	    // Go type: time
	    modTime: any;
	
	    static createFrom(source: any = {}) {
	        return new RemoteFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.mode = source["mode"];
	        this.linkTarget = source["linkTarget"];
	        this.size = source["size"];
	        this.isDir = source["isDir"];
	        this.isLink = source["isLink"];
	        this.modTime = this.convertValues(source["modTime"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DirListing {
	    path: string;
	    entries: RemoteFile[];
	    truncated?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DirListing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.entries = this.convertValues(source["entries"], RemoteFile);
	        this.truncated = source["truncated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

