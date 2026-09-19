export namespace main {
	
	export class ConnectRequest {
	    url: string;
	    state_dir: string;
	    token_file: string;
	    token: string;
	    password: string;
	    password_file: string;
	    ca_file: string;
	    client_name: string;
	    listener_addr: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.state_dir = source["state_dir"];
	        this.token_file = source["token_file"];
	        this.token = source["token"];
	        this.password = source["password"];
	        this.password_file = source["password_file"];
	        this.ca_file = source["ca_file"];
	        this.client_name = source["client_name"];
	        this.listener_addr = source["listener_addr"];
	    }
	}
	export class GenerateRequest {
	    listener_name: string;
	    type: string;
	    goos: string;
	    goarch: string;
	    sleep: string;
	    jitter: string;
	    url: string;
	    out_dir: string;
	    output_name: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.listener_name = source["listener_name"];
	        this.type = source["type"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.sleep = source["sleep"];
	        this.jitter = source["jitter"];
	        this.url = source["url"];
	        this.out_dir = source["out_dir"];
	        this.output_name = source["output_name"];
	    }
	}
	export class GenerateResponse {
	    path: string;
	    goos: string;
	    goarch: string;
	    sleep: string;
	    jitter: string;
	    url: string;
	    warnings?: string[];
	
	    static createFrom(source: any = {}) {
	        return new GenerateResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.goos = source["goos"];
	        this.goarch = source["goarch"];
	        this.sleep = source["sleep"];
	        this.jitter = source["jitter"];
	        this.url = source["url"];
	        this.warnings = source["warnings"];
	    }
	}
	export class QueueResponse {
	    task_id?: string;
	    local?: boolean;
	    output?: string;
	
	    static createFrom(source: any = {}) {
	        return new QueueResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.task_id = source["task_id"];
	        this.local = source["local"];
	        this.output = source["output"];
	    }
	}
	export class ProxyCommandResponse {
	    output: string;
	    proxy: string;
	    runner: string;
	    exit_code: number;
	    timed_out?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProxyCommandResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.output = source["output"];
	        this.proxy = source["proxy"];
	        this.runner = source["runner"];
	        this.exit_code = source["exit_code"];
	        this.timed_out = source["timed_out"];
	    }
	}
	export class ScriptManifestCommand {
	    name: string;
	    usage?: string;
	    description?: string;
	    wasm?: string;
	    object?: string;
	    bof?: string;
	    dylib?: string;
	    macho?: string;
	    args?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ScriptManifestCommand(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.usage = source["usage"];
	        this.description = source["description"];
	        this.wasm = source["wasm"];
	        this.object = source["object"];
	        this.bof = source["bof"];
	        this.dylib = source["dylib"];
	        this.macho = source["macho"];
	        this.args = source["args"];
	    }
	}
	export class ScriptManifest {
	    path: string;
	    name: string;
	    version?: string;
	    description?: string;
	    commands: ScriptManifestCommand[];
	
	    static createFrom(source: any = {}) {
	        return new ScriptManifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.commands = this.convertValues(source["commands"], ScriptManifestCommand);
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
	
	export class Snapshot {
	    connected: boolean;
	    api_url: string;
	    health: operatorapi.Health;
	    sessions: operatorapi.Session[];
	    listeners: operatorapi.Listener[];
	    clients: operatorapi.OperatorClient[];
	    audit: operatorapi.AuditEvent[];
	    // Go type: time
	    at: any;
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.api_url = source["api_url"];
	        this.health = this.convertValues(source["health"], operatorapi.Health);
	        this.sessions = this.convertValues(source["sessions"], operatorapi.Session);
	        this.listeners = this.convertValues(source["listeners"], operatorapi.Listener);
	        this.clients = this.convertValues(source["clients"], operatorapi.OperatorClient);
	        this.audit = this.convertValues(source["audit"], operatorapi.AuditEvent);
	        this.at = this.convertValues(source["at"], null);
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

export namespace operatorapi {
	
	export class AuditEvent {
	    // Go type: time
	    at: any;
	    type: string;
	    session_id?: string;
	    task_id?: string;
	    message?: string;
	    fields?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new AuditEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = this.convertValues(source["at"], null);
	        this.type = source["type"];
	        this.session_id = source["session_id"];
	        this.task_id = source["task_id"];
	        this.message = source["message"];
	        this.fields = source["fields"];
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
	export class DownloadRecord {
	    id: string;
	    session_id: string;
	    task_id: string;
	    current_task_id?: string;
	    task_ids?: string[];
	    operator?: string;
	    remote_path: string;
	    name: string;
	    size?: number;
	    total_size?: number;
	    received_size?: number;
	    chunk_size?: number;
	    chunks?: number;
	    next_offset?: number;
	    status: string;
	    error?: string;
	    server_path?: string;
	    // Go type: time
	    requested_at: any;
	    // Go type: time
	    completed_at?: any;
	
	    static createFrom(source: any = {}) {
	        return new DownloadRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.session_id = source["session_id"];
	        this.task_id = source["task_id"];
	        this.current_task_id = source["current_task_id"];
	        this.task_ids = source["task_ids"];
	        this.operator = source["operator"];
	        this.remote_path = source["remote_path"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.total_size = source["total_size"];
	        this.received_size = source["received_size"];
	        this.chunk_size = source["chunk_size"];
	        this.chunks = source["chunks"];
	        this.next_offset = source["next_offset"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.server_path = source["server_path"];
	        this.requested_at = this.convertValues(source["requested_at"], null);
	        this.completed_at = this.convertValues(source["completed_at"], null);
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
	export class Health {
	    status: string;
	    listener_addr: string;
	    sessions: number;
	    // Go type: time
	    started_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Health(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.listener_addr = source["listener_addr"];
	        this.sessions = source["sessions"];
	        this.started_at = this.convertValues(source["started_at"], null);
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
	export class Listener {
	    name: string;
	    type: string;
	    bind_addr: string;
	    public_url: string;
	    status: string;
	    error?: string;
	    // Go type: time
	    started_at?: any;
	
	    static createFrom(source: any = {}) {
	        return new Listener(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.bind_addr = source["bind_addr"];
	        this.public_url = source["public_url"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.started_at = this.convertValues(source["started_at"], null);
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
	export class Meta {
	    id?: string;
	    version?: string;
	    hostname?: string;
	    username?: string;
	    uid?: string;
	    gid?: string;
	    os?: string;
	    arch?: string;
	    pid?: string;
	    cwd?: string;
	    go_version?: string;
	    addrs?: string;
	
	    static createFrom(source: any = {}) {
	        return new Meta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.version = source["version"];
	        this.hostname = source["hostname"];
	        this.username = source["username"];
	        this.uid = source["uid"];
	        this.gid = source["gid"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.pid = source["pid"];
	        this.cwd = source["cwd"];
	        this.go_version = source["go_version"];
	        this.addrs = source["addrs"];
	    }
	}
	export class OperatorClient {
	    id: string;
	    name?: string;
	    remote_addr: string;
	    user_agent?: string;
	    // Go type: time
	    first_seen: any;
	    // Go type: time
	    last_seen: any;
	    requests: number;
	    event_stream: boolean;
	    active: boolean;
	    last_endpoint?: string;
	
	    static createFrom(source: any = {}) {
	        return new OperatorClient(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.remote_addr = source["remote_addr"];
	        this.user_agent = source["user_agent"];
	        this.first_seen = this.convertValues(source["first_seen"], null);
	        this.last_seen = this.convertValues(source["last_seen"], null);
	        this.requests = source["requests"];
	        this.event_stream = source["event_stream"];
	        this.active = source["active"];
	        this.last_endpoint = source["last_endpoint"];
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
	export class OperatorCommandEvent {
	    // Go type: time
	    at: any;
	    operator?: string;
	    session_id?: string;
	    line: string;
	    line_type?: string;
	    source?: string;
	
	    static createFrom(source: any = {}) {
	        return new OperatorCommandEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = this.convertValues(source["at"], null);
	        this.operator = source["operator"];
	        this.session_id = source["session_id"];
	        this.line = source["line"];
	        this.line_type = source["line_type"];
	        this.source = source["source"];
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
	export class ProxyPivot {
	    id: string;
	    type: string;
	    session_id?: string;
	    bind_addr?: string;
	    destination?: string;
	    status: string;
	    // Go type: time
	    started_at?: any;
	
	    static createFrom(source: any = {}) {
	        return new ProxyPivot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.session_id = source["session_id"];
	        this.bind_addr = source["bind_addr"];
	        this.destination = source["destination"];
	        this.status = source["status"];
	        this.started_at = this.convertValues(source["started_at"], null);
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
	export class ResultEvent {
	    session_id: string;
	    task_id: string;
	    data?: string;
	    error?: string;
	    // Go type: time
	    at: any;
	    event_type?: string;
	    operator?: string;
	    line?: string;
	    line_type?: string;
	
	    static createFrom(source: any = {}) {
	        return new ResultEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.session_id = source["session_id"];
	        this.task_id = source["task_id"];
	        this.data = source["data"];
	        this.error = source["error"];
	        this.at = this.convertValues(source["at"], null);
	        this.event_type = source["event_type"];
	        this.operator = source["operator"];
	        this.line = source["line"];
	        this.line_type = source["line_type"];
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
	    meta?: Meta;
	    // Go type: time
	    last_seen: any;
	    live: boolean;
	    listener_name?: string;
	    listener_type?: string;
	    note?: string;
	    tags?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Session(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.meta = this.convertValues(source["meta"], Meta);
	        this.last_seen = this.convertValues(source["last_seen"], null);
	        this.live = source["live"];
	        this.listener_name = source["listener_name"];
	        this.listener_type = source["listener_type"];
	        this.note = source["note"];
	        this.tags = source["tags"];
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
	export class Task {
	    id: string;
	    session_id?: string;
	    cmd: string;
	    args?: string[];
	    operator?: string;
	    state: string;
	    // Go type: time
	    queued_at: any;
	    // Go type: time
	    sent_at?: any;
	    // Go type: time
	    done_at?: any;
	    // Go type: time
	    expires_at?: any;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.session_id = source["session_id"];
	        this.cmd = source["cmd"];
	        this.args = source["args"];
	        this.operator = source["operator"];
	        this.state = source["state"];
	        this.queued_at = this.convertValues(source["queued_at"], null);
	        this.sent_at = this.convertValues(source["sent_at"], null);
	        this.done_at = this.convertValues(source["done_at"], null);
	        this.expires_at = this.convertValues(source["expires_at"], null);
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
	export class UploadRecord {
	    id: string;
	    session_id: string;
	    task_id: string;
	    current_task_id?: string;
	    task_ids?: string[];
	    operator?: string;
	    local_name: string;
	    remote_path: string;
	    size?: number;
	    sent_size?: number;
	    chunk_size?: number;
	    chunks?: number;
	    next_offset?: number;
	    status: string;
	    error?: string;
	    server_path?: string;
	    sha256?: string;
	    // Go type: time
	    requested_at: any;
	    // Go type: time
	    completed_at?: any;
	
	    static createFrom(source: any = {}) {
	        return new UploadRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.session_id = source["session_id"];
	        this.task_id = source["task_id"];
	        this.current_task_id = source["current_task_id"];
	        this.task_ids = source["task_ids"];
	        this.operator = source["operator"];
	        this.local_name = source["local_name"];
	        this.remote_path = source["remote_path"];
	        this.size = source["size"];
	        this.sent_size = source["sent_size"];
	        this.chunk_size = source["chunk_size"];
	        this.chunks = source["chunks"];
	        this.next_offset = source["next_offset"];
	        this.status = source["status"];
	        this.error = source["error"];
	        this.server_path = source["server_path"];
	        this.sha256 = source["sha256"];
	        this.requested_at = this.convertValues(source["requested_at"], null);
	        this.completed_at = this.convertValues(source["completed_at"], null);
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
