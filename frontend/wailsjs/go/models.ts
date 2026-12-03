export namespace main {
	
	export class FileItemInfo {
	    path: string;
	    name: string;
	    size: string;
	    isDir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileItemInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.isDir = source["isDir"];
	    }
	}
	export class ServiceInfo {
	    url: string;
	    qrBase64: string;
	    target: string;
	
	    static createFrom(source: any = {}) {
	        return new ServiceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.qrBase64 = source["qrBase64"];
	        this.target = source["target"];
	    }
	}

}

