export namespace config {
	
	export class Config {
	    stackPath: string;
	    gcBinPath: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stackPath = source["stackPath"];
	        this.gcBinPath = source["gcBinPath"];
	    }
	}

}

export namespace doctor {
	
	export class Check {
	    name: string;
	    ok: boolean;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new Check(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ok = source["ok"];
	        this.detail = source["detail"];
	    }
	}

}

export namespace gcstack {
	
	export class Node {
	    name: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new Node(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.status = source["status"];
	    }
	}
	export class ClusterState {
	    up: boolean;
	    nodes: Node[];
	    registryUp: boolean;
	    ingressReady: boolean;
	    healthyReleases: number;
	    totalReleases: number;
	
	    static createFrom(source: any = {}) {
	        return new ClusterState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.up = source["up"];
	        this.nodes = this.convertValues(source["nodes"], Node);
	        this.registryUp = source["registryUp"];
	        this.ingressReady = source["ingressReady"];
	        this.healthyReleases = source["healthyReleases"];
	        this.totalReleases = source["totalReleases"];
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
	
	export class ProjectView {
	    id: string;
	    name: string;
	    group: string;
	    path: string;
	    parent?: string;
	    cloned: boolean;
	    hasStackFile: boolean;
	    invalid: boolean;
	    dependencies: string[];
	    releases: string[];
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new ProjectView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.group = source["group"];
	        this.path = source["path"];
	        this.parent = source["parent"];
	        this.cloned = source["cloned"];
	        this.hasStackFile = source["hasStackFile"];
	        this.invalid = source["invalid"];
	        this.dependencies = source["dependencies"];
	        this.releases = source["releases"];
	        this.status = source["status"];
	    }
	}

}

