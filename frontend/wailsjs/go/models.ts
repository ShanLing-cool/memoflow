export namespace model {
	
	export class TransitionLog {
	    transition_time: string;
	    from_label: string;
	    to_label: string;
	
	    static createFrom(source: any = {}) {
	        return new TransitionLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.transition_time = source["transition_time"];
	        this.from_label = source["from_label"];
	        this.to_label = source["to_label"];
	    }
	}
	export class Subtask {
	    subtask_id: string;
	    subtask_text: string;
	    done_flag: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Subtask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.subtask_id = source["subtask_id"];
	        this.subtask_text = source["subtask_text"];
	        this.done_flag = source["done_flag"];
	    }
	}
	export class Memo {
	    memo_id: string;
	    memo_content: string;
	    category_id: string;
	    todo_flag: boolean;
	    status_id: string;
	    due_date: string;
	    tags: string[];
	    subtasks: Subtask[];
	    transitions: TransitionLog[];
	    archived_flag: boolean;
	    deleted: number;
	    create_time: string;
	    update_time: string;
	    completed_time: string;
	
	    static createFrom(source: any = {}) {
	        return new Memo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.memo_id = source["memo_id"];
	        this.memo_content = source["memo_content"];
	        this.category_id = source["category_id"];
	        this.todo_flag = source["todo_flag"];
	        this.status_id = source["status_id"];
	        this.due_date = source["due_date"];
	        this.tags = source["tags"];
	        this.subtasks = this.convertValues(source["subtasks"], Subtask);
	        this.transitions = this.convertValues(source["transitions"], TransitionLog);
	        this.archived_flag = source["archived_flag"];
	        this.deleted = source["deleted"];
	        this.create_time = source["create_time"];
	        this.update_time = source["update_time"];
	        this.completed_time = source["completed_time"];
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
	export class StatusNode {
	    status_id: string;
	    status_label: string;
	    status_color: string;
	    terminal_flag: boolean;
	    sort_order: number;
	
	    static createFrom(source: any = {}) {
	        return new StatusNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status_id = source["status_id"];
	        this.status_label = source["status_label"];
	        this.status_color = source["status_color"];
	        this.terminal_flag = source["terminal_flag"];
	        this.sort_order = source["sort_order"];
	    }
	}
	export class Category {
	    category_id: string;
	    category_name: string;
	    category_icon: string;
	    category_color: string;
	    default_todo_flag: boolean;
	    sort_order: number;
	    create_time: string;
	
	    static createFrom(source: any = {}) {
	        return new Category(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category_id = source["category_id"];
	        this.category_name = source["category_name"];
	        this.category_icon = source["category_icon"];
	        this.category_color = source["category_color"];
	        this.default_todo_flag = source["default_todo_flag"];
	        this.sort_order = source["sort_order"];
	        this.create_time = source["create_time"];
	    }
	}
	export class AppData {
	    schema_version: number;
	    categories: Category[];
	    statuses: StatusNode[];
	    memos: Memo[];
	
	    static createFrom(source: any = {}) {
	        return new AppData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schema_version = source["schema_version"];
	        this.categories = this.convertValues(source["categories"], Category);
	        this.statuses = this.convertValues(source["statuses"], StatusNode);
	        this.memos = this.convertValues(source["memos"], Memo);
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
	export class AppSettings {
	    hotkey: string;
	    hotkey_enabled_flag: boolean;
	    close_to_tray_flag: boolean;
	    autostart_flag: boolean;
	    theme_mode: string;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hotkey = source["hotkey"];
	        this.hotkey_enabled_flag = source["hotkey_enabled_flag"];
	        this.close_to_tray_flag = source["close_to_tray_flag"];
	        this.autostart_flag = source["autostart_flag"];
	        this.theme_mode = source["theme_mode"];
	    }
	}
	export class BootstrapResponse {
	    data: AppData;
	    settings: AppSettings;
	    hotkey_warning: string;
	
	    static createFrom(source: any = {}) {
	        return new BootstrapResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = this.convertValues(source["data"], AppData);
	        this.settings = this.convertValues(source["settings"], AppSettings);
	        this.hotkey_warning = source["hotkey_warning"];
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
	
	export class CategoryInput {
	    category_id: string;
	    category_name: string;
	    category_icon: string;
	    category_color: string;
	    default_todo_flag: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CategoryInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category_id = source["category_id"];
	        this.category_name = source["category_name"];
	        this.category_icon = source["category_icon"];
	        this.category_color = source["category_color"];
	        this.default_todo_flag = source["default_todo_flag"];
	    }
	}
	export class CreateMemoInput {
	    memo_content: string;
	    category_id: string;
	    todo_flag: boolean;
	    due_date: string;
	    subtasks: string[];
	
	    static createFrom(source: any = {}) {
	        return new CreateMemoInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.memo_content = source["memo_content"];
	        this.category_id = source["category_id"];
	        this.todo_flag = source["todo_flag"];
	        this.due_date = source["due_date"];
	        this.subtasks = source["subtasks"];
	    }
	}
	
	export class StatusInput {
	    status_id: string;
	    status_label: string;
	    status_color: string;
	    terminal_flag: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StatusInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status_id = source["status_id"];
	        this.status_label = source["status_label"];
	        this.status_color = source["status_color"];
	        this.terminal_flag = source["terminal_flag"];
	    }
	}
	
	
	
	export class UpdateMemoInput {
	    memo_id: string;
	    memo_content: string;
	    category_id: string;
	    todo_flag: boolean;
	    status_id: string;
	    due_date: string;
	    subtasks: Subtask[];
	
	    static createFrom(source: any = {}) {
	        return new UpdateMemoInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.memo_id = source["memo_id"];
	        this.memo_content = source["memo_content"];
	        this.category_id = source["category_id"];
	        this.todo_flag = source["todo_flag"];
	        this.status_id = source["status_id"];
	        this.due_date = source["due_date"];
	        this.subtasks = this.convertValues(source["subtasks"], Subtask);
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

