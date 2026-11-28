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

}

