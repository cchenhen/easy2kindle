export namespace main {
	
	export class Book {
	    id: string;
	    title: string;
	    author: string;
	    description: string;
	    format: string;
	    filePath: string;
	    addedAt: number;
	    coverPath: string;
	    chapters: string[];
	    chapterPattern: string;
	
	    static createFrom(source: any = {}) {
	        return new Book(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.author = source["author"];
	        this.description = source["description"];
	        this.format = source["format"];
	        this.filePath = source["filePath"];
	        this.addedAt = source["addedAt"];
	        this.coverPath = source["coverPath"];
	        this.chapters = source["chapters"];
	        this.chapterPattern = source["chapterPattern"];
	    }
	}
	export class Config {
	    libraryPath: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.libraryPath = source["libraryPath"];
	    }
	}
	export class TransferResult {
	    success: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new TransferResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	    }
	}

}

