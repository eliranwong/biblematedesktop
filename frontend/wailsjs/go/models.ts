export namespace ai {
	
	export class Message {
	    role: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.content = source["content"];
	    }
	}

}

export namespace config {
	
	export class UserSettings {
	    font_size: number;
	    primary_color: string;
	    secondary_color: string;
	    negative_color: string;
	    avatar: string;
	    custom_token: string;
	    primary_bible: string;
	    secondary_bible: string;
	    favorite_commentary: string;
	    favorite_commentaries: string[];
	    favorite_encyclopedia: string;
	    favorite_lexicon: string;
	    hebrew_lexicon: string;
	    greek_lexicon: string;
	    opb_ot_trans1: string;
	    opb_ot_trans2: string;
	    opb_nt_trans1: string;
	    opb_nt_trans2: string;
	    odb_ot_trans: string;
	    odb_nt_trans: string;
	    verse_comparison_mode: string;
	    verse_comparison_bibles: string[];
	    chapter_comparison_mode: string;
	    chapter_comparison_bibles: string[];
	    compare_chapter_verse_by_verse: boolean;
	    compare_chapter_diff: boolean;
	    multitool_last: any;
	    multitool_custom_presets: Record<string, any>;
	    multitool_cols: number;
	    multitool_height_scale: number;
	    bookmarks: any[];
	    reading_history: any[];
	    verse_highlights: Record<string, string>;
	    reading_plan_completed: number[];
	    ai_backend: string;
	    ai_model: string;
	    workspace_backend: string;
	    api_endpoint: string;
	    api_key: string;
	    ui_language: string;
	    dark_mode: boolean;
	    hover_tooltip: boolean;
	    notes: boolean;
	    search_case_sensitivity: boolean;
	    search_mode: number;
	    top_similar_entries: number;
	    top_similar_verses: number;
	    default_number_of_tabs1: number;
	    default_number_of_tabs2: number;
	    layout_swap_button: boolean;
	    bible_select_button: boolean;
	    show_tabs: boolean;
	    loop_audio: boolean;
	    loop_podcast: boolean;
	    prompt_engineering: boolean;
	    use_agent: boolean;
	    auto_scroll: boolean;
	    auto_tool_selection: boolean;
	    chat_mode_review: boolean;
	    max_tokens: number;
	    temperature: number;
	    layout: number;
	    data_dir_override: string;
	    enable_local_http_api: boolean;
	    http_port: number;
	    verses_limit: number;
	    google_client_id: string;
	    google_client_secret: string;
	    tabs_state: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new UserSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.font_size = source["font_size"];
	        this.primary_color = source["primary_color"];
	        this.secondary_color = source["secondary_color"];
	        this.negative_color = source["negative_color"];
	        this.avatar = source["avatar"];
	        this.custom_token = source["custom_token"];
	        this.primary_bible = source["primary_bible"];
	        this.secondary_bible = source["secondary_bible"];
	        this.favorite_commentary = source["favorite_commentary"];
	        this.favorite_commentaries = source["favorite_commentaries"];
	        this.favorite_encyclopedia = source["favorite_encyclopedia"];
	        this.favorite_lexicon = source["favorite_lexicon"];
	        this.hebrew_lexicon = source["hebrew_lexicon"];
	        this.greek_lexicon = source["greek_lexicon"];
	        this.opb_ot_trans1 = source["opb_ot_trans1"];
	        this.opb_ot_trans2 = source["opb_ot_trans2"];
	        this.opb_nt_trans1 = source["opb_nt_trans1"];
	        this.opb_nt_trans2 = source["opb_nt_trans2"];
	        this.odb_ot_trans = source["odb_ot_trans"];
	        this.odb_nt_trans = source["odb_nt_trans"];
	        this.verse_comparison_mode = source["verse_comparison_mode"];
	        this.verse_comparison_bibles = source["verse_comparison_bibles"];
	        this.chapter_comparison_mode = source["chapter_comparison_mode"];
	        this.chapter_comparison_bibles = source["chapter_comparison_bibles"];
	        this.compare_chapter_verse_by_verse = source["compare_chapter_verse_by_verse"];
	        this.compare_chapter_diff = source["compare_chapter_diff"];
	        this.multitool_last = source["multitool_last"];
	        this.multitool_custom_presets = source["multitool_custom_presets"];
	        this.multitool_cols = source["multitool_cols"];
	        this.multitool_height_scale = source["multitool_height_scale"];
	        this.bookmarks = source["bookmarks"];
	        this.reading_history = source["reading_history"];
	        this.verse_highlights = source["verse_highlights"];
	        this.reading_plan_completed = source["reading_plan_completed"];
	        this.ai_backend = source["ai_backend"];
	        this.ai_model = source["ai_model"];
	        this.workspace_backend = source["workspace_backend"];
	        this.api_endpoint = source["api_endpoint"];
	        this.api_key = source["api_key"];
	        this.ui_language = source["ui_language"];
	        this.dark_mode = source["dark_mode"];
	        this.hover_tooltip = source["hover_tooltip"];
	        this.notes = source["notes"];
	        this.search_case_sensitivity = source["search_case_sensitivity"];
	        this.search_mode = source["search_mode"];
	        this.top_similar_entries = source["top_similar_entries"];
	        this.top_similar_verses = source["top_similar_verses"];
	        this.default_number_of_tabs1 = source["default_number_of_tabs1"];
	        this.default_number_of_tabs2 = source["default_number_of_tabs2"];
	        this.layout_swap_button = source["layout_swap_button"];
	        this.bible_select_button = source["bible_select_button"];
	        this.show_tabs = source["show_tabs"];
	        this.loop_audio = source["loop_audio"];
	        this.loop_podcast = source["loop_podcast"];
	        this.prompt_engineering = source["prompt_engineering"];
	        this.use_agent = source["use_agent"];
	        this.auto_scroll = source["auto_scroll"];
	        this.auto_tool_selection = source["auto_tool_selection"];
	        this.chat_mode_review = source["chat_mode_review"];
	        this.max_tokens = source["max_tokens"];
	        this.temperature = source["temperature"];
	        this.layout = source["layout"];
	        this.data_dir_override = source["data_dir_override"];
	        this.enable_local_http_api = source["enable_local_http_api"];
	        this.http_port = source["http_port"];
	        this.verses_limit = source["verses_limit"];
	        this.google_client_id = source["google_client_id"];
	        this.google_client_secret = source["google_client_secret"];
	        this.tabs_state = source["tabs_state"];
	    }
	}

}

export namespace db {
	
	export class SearchVerseResult {
	    ref: string;
	    content: string;
	    bible: string;
	    b: number;
	    c: number;
	    v: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchVerseResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.content = source["content"];
	        this.bible = source["bible"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	    }
	}
	export class BibleSearchResponse {
	    results: SearchVerseResult[];
	    book_counts: Record<number, number>;
	    chapter_counts: Record<string, number>;
	    limit_reached: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BibleSearchResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.results = this.convertValues(source["results"], SearchVerseResult);
	        this.book_counts = source["book_counts"];
	        this.chapter_counts = source["chapter_counts"];
	        this.limit_reached = source["limit_reached"];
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
	export class CollectionEntry {
	    tool: number;
	    number: number;
	    topic: string;
	    passages: string;
	
	    static createFrom(source: any = {}) {
	        return new CollectionEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tool = source["tool"];
	        this.number = source["number"];
	        this.topic = source["topic"];
	        this.passages = source["passages"];
	    }
	}
	export class MorphWord {
	    word_id: number;
	    clause_id: number;
	    b: number;
	    c: number;
	    v: number;
	    word: string;
	    lexical_entry: string;
	    morphology_code: string;
	    morphology: string;
	    lexeme: string;
	    transliteration: string;
	    pronunciation: string;
	    interlinear: string;
	    translation: string;
	    gloss: string;
	
	    static createFrom(source: any = {}) {
	        return new MorphWord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word_id = source["word_id"];
	        this.clause_id = source["clause_id"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.word = source["word"];
	        this.lexical_entry = source["lexical_entry"];
	        this.morphology_code = source["morphology_code"];
	        this.morphology = source["morphology"];
	        this.lexeme = source["lexeme"];
	        this.transliteration = source["transliteration"];
	        this.pronunciation = source["pronunciation"];
	        this.interlinear = source["interlinear"];
	        this.translation = source["translation"];
	        this.gloss = source["gloss"];
	    }
	}
	export class PeopleRelation {
	    person_id: number;
	    name: string;
	    sex: string;
	    related_person_id: number;
	    relationship: string;
	    relationship_order: number;
	
	    static createFrom(source: any = {}) {
	        return new PeopleRelation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.person_id = source["person_id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	        this.related_person_id = source["related_person_id"];
	        this.relationship = source["relationship"];
	        this.relationship_order = source["relationship_order"];
	    }
	}
	
	export class TooltipData {
	    description: string;
	    links: string;
	
	    static createFrom(source: any = {}) {
	        return new TooltipData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.description = source["description"];
	        this.links = source["links"];
	    }
	}
	export class VerseRow {
	    b: number;
	    c: number;
	    v: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new VerseRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.text = source["text"];
	    }
	}

}

export namespace i18n {
	
	export class TranslationBundle {
	    eng: Record<string, string>;
	    tc: Record<string, string>;
	    sc: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new TranslationBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eng = source["eng"];
	        this.tc = source["tc"];
	        this.sc = source["sc"];
	    }
	}

}

export namespace main {
	
	export class AudioTrack {
	    verse: number;
	    label: string;
	    text: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioTrack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.verse = source["verse"];
	        this.label = source["label"];
	        this.text = source["text"];
	        this.url = source["url"];
	    }
	}

}

export namespace mcp_tools {
	
	export class Data {
	    tools: Record<string, string>;
	    elements: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Data(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tools = source["tools"];
	        this.elements = source["elements"];
	    }
	}

}

export namespace parser {
	
	export class BooksData {
	    abbrev: Record<string, any>;
	    chapters: Record<string, number>;
	    verses: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new BooksData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.abbrev = source["abbrev"];
	        this.chapters = source["chapters"];
	        this.verses = source["verses"];
	    }
	}

}

export namespace staticdata {
	
	export class BibleEvent {
	    year: string;
	    event: string;
	    reference: string;
	
	    static createFrom(source: any = {}) {
	        return new BibleEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.event = source["event"];
	        this.reference = source["reference"];
	    }
	}

}

