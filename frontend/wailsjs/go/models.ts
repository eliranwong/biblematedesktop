export namespace ai {
	
	export class AgentBackend {
	    id: string;
	    label: string;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AgentBackend(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.available = source["available"];
	    }
	}
	export class AgentPersona {
	    name: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentPersona(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	    }
	}
	export class AgentCatalog {
	    backend: string;
	    personas: AgentPersona[];
	    skills: string[];
	    commands: string[];
	
	    static createFrom(source: any = {}) {
	        return new AgentCatalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.backend = source["backend"];
	        this.personas = this.convertValues(source["personas"], AgentPersona);
	        this.skills = source["skills"];
	        this.commands = source["commands"];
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
	export class AgentLookup {
	    direct: boolean;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentLookup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.direct = source["direct"];
	        this.text = source["text"];
	    }
	}
	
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
	
	export class ScreenPos {
	    x: number;
	    y: number;
	
	    static createFrom(source: any = {}) {
	        return new ScreenPos(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	    }
	}
	export class UserSettings {
	    font_size: number;
	    line_height: number;
	    max_reading_width: number;
	    primary_color: string;
	    secondary_color: string;
	    negative_color: string;
	    highlight_labels?: Record<string, string>;
	    avatar: string;
	    custom_token: string;
	    primary_bible: string;
	    secondary_bible: string;
	    favorite_commentary: string;
	    favorite_commentaries: string[];
	    favorite_tool: string;
	    favorite_encyclopedia: string;
	    favorite_book: string;
	    favorite_lexicon: string;
	    hebrew_lexicon: string;
	    greek_lexicon: string;
	    opb_ot_trans1: string;
	    opb_ot_trans2: string;
	    opb_nt_trans1: string;
	    opb_nt_trans2: string;
	    odb_ot_trans: string;
	    odb_nt_trans: string;
	    arlxx_par_trans1: string;
	    arlxx_par_trans2: string;
	    arlxx_par_a_trans1: string;
	    arlxx_par_a_trans2: string;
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
	    lxx_pair_min_conf: number;
	    lxx_show_mapped_words: boolean;
	    reverse_interlinear: boolean;
	    bigger_interlinear: boolean;
	    show_ahgb_bibles: boolean;
	    show_arlxx_bibles: boolean;
	    show_arlxx_a_bibles: boolean;
	    notes: boolean;
	    sync: boolean;
	    bible_target_area: number;
	    search_case_sensitivity: boolean;
	    search_mode: number;
	    top_similar_entries: number;
	    top_similar_verses: number;
	    default_number_of_tabs1: number;
	    default_number_of_tabs2: number;
	    layout_swap_button: boolean;
	    layout_swap_button_pos?: ScreenPos;
	    bible_select_button: boolean;
	    bible_select_button_pos?: ScreenPos;
	    selection_action_bar: boolean;
	    english_accent: string;
	    chinese_accent: string;
	    show_tabs: boolean;
	    show_focus_button: boolean;
	    check_library_on_launch: boolean;
	    check_app_on_launch: boolean;
	    loop_audio: boolean;
	    loop_podcast: boolean;
	    keep_audio_playing: boolean;
	    media_rate: number;
	    prompt_engineering: boolean;
	    use_agent: boolean;
	    auto_scroll: boolean;
	    auto_tool_selection: boolean;
	    chat_mode_review: boolean;
	    max_tokens: number;
	    temperature: number;
	    layout: number;
	    data_dir_override: string;
	    developer_data_token: string;
	    replace_audio: boolean;
	    enable_local_http_api: boolean;
	    http_port: number;
	    verses_limit: number;
	    cache_bible_search: boolean;
	    simple_bible_menu: boolean;
	    compare_chapter_in_bible_area: boolean;
	    default_tool: string;
	    google_client_id: string;
	    google_client_secret: string;
	    google_redirect_uri: string;
	    ollama_server: string;
	    agent_mode: string;
	    remote_agent_url: string;
	    remote_agent_token: string;
	    shortcuts: Record<string, string>;
	    tabs_state: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new UserSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.font_size = source["font_size"];
	        this.line_height = source["line_height"];
	        this.max_reading_width = source["max_reading_width"];
	        this.primary_color = source["primary_color"];
	        this.secondary_color = source["secondary_color"];
	        this.negative_color = source["negative_color"];
	        this.highlight_labels = source["highlight_labels"];
	        this.avatar = source["avatar"];
	        this.custom_token = source["custom_token"];
	        this.primary_bible = source["primary_bible"];
	        this.secondary_bible = source["secondary_bible"];
	        this.favorite_commentary = source["favorite_commentary"];
	        this.favorite_commentaries = source["favorite_commentaries"];
	        this.favorite_tool = source["favorite_tool"];
	        this.favorite_encyclopedia = source["favorite_encyclopedia"];
	        this.favorite_book = source["favorite_book"];
	        this.favorite_lexicon = source["favorite_lexicon"];
	        this.hebrew_lexicon = source["hebrew_lexicon"];
	        this.greek_lexicon = source["greek_lexicon"];
	        this.opb_ot_trans1 = source["opb_ot_trans1"];
	        this.opb_ot_trans2 = source["opb_ot_trans2"];
	        this.opb_nt_trans1 = source["opb_nt_trans1"];
	        this.opb_nt_trans2 = source["opb_nt_trans2"];
	        this.odb_ot_trans = source["odb_ot_trans"];
	        this.odb_nt_trans = source["odb_nt_trans"];
	        this.arlxx_par_trans1 = source["arlxx_par_trans1"];
	        this.arlxx_par_trans2 = source["arlxx_par_trans2"];
	        this.arlxx_par_a_trans1 = source["arlxx_par_a_trans1"];
	        this.arlxx_par_a_trans2 = source["arlxx_par_a_trans2"];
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
	        this.lxx_pair_min_conf = source["lxx_pair_min_conf"];
	        this.lxx_show_mapped_words = source["lxx_show_mapped_words"];
	        this.reverse_interlinear = source["reverse_interlinear"];
	        this.bigger_interlinear = source["bigger_interlinear"];
	        this.show_ahgb_bibles = source["show_ahgb_bibles"];
	        this.show_arlxx_bibles = source["show_arlxx_bibles"];
	        this.show_arlxx_a_bibles = source["show_arlxx_a_bibles"];
	        this.notes = source["notes"];
	        this.sync = source["sync"];
	        this.bible_target_area = source["bible_target_area"];
	        this.search_case_sensitivity = source["search_case_sensitivity"];
	        this.search_mode = source["search_mode"];
	        this.top_similar_entries = source["top_similar_entries"];
	        this.top_similar_verses = source["top_similar_verses"];
	        this.default_number_of_tabs1 = source["default_number_of_tabs1"];
	        this.default_number_of_tabs2 = source["default_number_of_tabs2"];
	        this.layout_swap_button = source["layout_swap_button"];
	        this.layout_swap_button_pos = this.convertValues(source["layout_swap_button_pos"], ScreenPos);
	        this.bible_select_button = source["bible_select_button"];
	        this.bible_select_button_pos = this.convertValues(source["bible_select_button_pos"], ScreenPos);
	        this.selection_action_bar = source["selection_action_bar"];
	        this.english_accent = source["english_accent"];
	        this.chinese_accent = source["chinese_accent"];
	        this.show_tabs = source["show_tabs"];
	        this.show_focus_button = source["show_focus_button"];
	        this.check_library_on_launch = source["check_library_on_launch"];
	        this.check_app_on_launch = source["check_app_on_launch"];
	        this.loop_audio = source["loop_audio"];
	        this.loop_podcast = source["loop_podcast"];
	        this.keep_audio_playing = source["keep_audio_playing"];
	        this.media_rate = source["media_rate"];
	        this.prompt_engineering = source["prompt_engineering"];
	        this.use_agent = source["use_agent"];
	        this.auto_scroll = source["auto_scroll"];
	        this.auto_tool_selection = source["auto_tool_selection"];
	        this.chat_mode_review = source["chat_mode_review"];
	        this.max_tokens = source["max_tokens"];
	        this.temperature = source["temperature"];
	        this.layout = source["layout"];
	        this.data_dir_override = source["data_dir_override"];
	        this.developer_data_token = source["developer_data_token"];
	        this.replace_audio = source["replace_audio"];
	        this.enable_local_http_api = source["enable_local_http_api"];
	        this.http_port = source["http_port"];
	        this.verses_limit = source["verses_limit"];
	        this.cache_bible_search = source["cache_bible_search"];
	        this.simple_bible_menu = source["simple_bible_menu"];
	        this.compare_chapter_in_bible_area = source["compare_chapter_in_bible_area"];
	        this.default_tool = source["default_tool"];
	        this.google_client_id = source["google_client_id"];
	        this.google_client_secret = source["google_client_secret"];
	        this.google_redirect_uri = source["google_redirect_uri"];
	        this.ollama_server = source["ollama_server"];
	        this.agent_mode = source["agent_mode"];
	        this.remote_agent_url = source["remote_agent_url"];
	        this.remote_agent_token = source["remote_agent_token"];
	        this.shortcuts = source["shortcuts"];
	        this.tabs_state = source["tabs_state"];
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

export namespace db {
	
	export class BibleNameAlias {
	    nameEn: string;
	    nameTc?: string;
	    nameSc?: string;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new BibleNameAlias(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nameEn = source["nameEn"];
	        this.nameTc = source["nameTc"];
	        this.nameSc = source["nameSc"];
	        this.note = source["note"];
	    }
	}
	export class BibleNameEntry {
	    lexicalEntry?: string;
	    testament: string;
	    lexeme: string;
	    script?: string;
	    transliteration?: string;
	    nameEn: string;
	    nameTc?: string;
	    nameSc?: string;
	    category?: string;
	    meaningEn?: string;
	    meaningTc?: string;
	    meaningSc?: string;
	    confidence?: string;
	    firstBookNo?: number;
	    firstBook?: string;
	    firstChapter?: number;
	    firstVerse?: number;
	    firstReference?: string;
	    occCount?: number;
	    exlbpIds?: string[];
	    exlblIds?: string[];
	    aliases?: BibleNameAlias[];
	
	    static createFrom(source: any = {}) {
	        return new BibleNameEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lexicalEntry = source["lexicalEntry"];
	        this.testament = source["testament"];
	        this.lexeme = source["lexeme"];
	        this.script = source["script"];
	        this.transliteration = source["transliteration"];
	        this.nameEn = source["nameEn"];
	        this.nameTc = source["nameTc"];
	        this.nameSc = source["nameSc"];
	        this.category = source["category"];
	        this.meaningEn = source["meaningEn"];
	        this.meaningTc = source["meaningTc"];
	        this.meaningSc = source["meaningSc"];
	        this.confidence = source["confidence"];
	        this.firstBookNo = source["firstBookNo"];
	        this.firstBook = source["firstBook"];
	        this.firstChapter = source["firstChapter"];
	        this.firstVerse = source["firstVerse"];
	        this.firstReference = source["firstReference"];
	        this.occCount = source["occCount"];
	        this.exlbpIds = source["exlbpIds"];
	        this.exlblIds = source["exlblIds"];
	        this.aliases = this.convertValues(source["aliases"], BibleNameAlias);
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
	export class SmartExpansionGroup {
	    term: string;
	    expansions: string[];
	
	    static createFrom(source: any = {}) {
	        return new SmartExpansionGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.term = source["term"];
	        this.expansions = source["expansions"];
	    }
	}
	export class SearchVerseResult {
	    ref: string;
	    content: string;
	    bible: string;
	    b: number;
	    c: number;
	    v: number;
	    source?: boolean;
	    hits?: string[];
	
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
	        this.source = source["source"];
	        this.hits = source["hits"];
	    }
	}
	export class BibleSearchResponse {
	    results: SearchVerseResult[];
	    book_counts: Record<number, number>;
	    chapter_counts: Record<string, number>;
	    hit_counts: Record<number, number>;
	    hit_chapter_counts: Record<string, number>;
	    limit_reached: boolean;
	    smart_expansions?: SmartExpansionGroup[];
	    smart_exact_terms?: string[];
	    smart_expanded_terms?: string[];
	
	    static createFrom(source: any = {}) {
	        return new BibleSearchResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.results = this.convertValues(source["results"], SearchVerseResult);
	        this.book_counts = source["book_counts"];
	        this.chapter_counts = source["chapter_counts"];
	        this.hit_counts = source["hit_counts"];
	        this.hit_chapter_counts = source["hit_chapter_counts"];
	        this.limit_reached = source["limit_reached"];
	        this.smart_expansions = this.convertValues(source["smart_expansions"], SmartExpansionGroup);
	        this.smart_exact_terms = source["smart_exact_terms"];
	        this.smart_expanded_terms = source["smart_expanded_terms"];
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
	export class BookChapter {
	    id: number;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new BookChapter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	    }
	}
	export class BookHit {
	    id: number;
	    title: string;
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new BookHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.snippet = source["snippet"];
	    }
	}
	export class ChineseCedictEntry {
	    trad: string;
	    simp: string;
	    pinyin?: string;
	    defs: string[];
	
	    static createFrom(source: any = {}) {
	        return new ChineseCedictEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.trad = source["trad"];
	        this.simp = source["simp"];
	        this.pinyin = source["pinyin"];
	        this.defs = source["defs"];
	    }
	}
	export class ChineseMoedictDef {
	    pos?: string;
	    def: string;
	    examples?: string[];
	    synonyms?: string[];
	    antonyms?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ChineseMoedictDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pos = source["pos"];
	        this.def = source["def"];
	        this.examples = source["examples"];
	        this.synonyms = source["synonyms"];
	        this.antonyms = source["antonyms"];
	    }
	}
	export class ChineseMoedictEntry {
	    trad: string;
	    simp: string;
	    pinyin?: string;
	    bopomofo?: string;
	    defs: ChineseMoedictDef[];
	
	    static createFrom(source: any = {}) {
	        return new ChineseMoedictEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.trad = source["trad"];
	        this.simp = source["simp"];
	        this.pinyin = source["pinyin"];
	        this.bopomofo = source["bopomofo"];
	        this.defs = this.convertValues(source["defs"], ChineseMoedictDef);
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
	export class ChineseLookupResult {
	    query: string;
	    cleaned: string;
	    moedict: ChineseMoedictEntry[];
	    cedict: ChineseCedictEntry[];
	    bibleNames?: BibleNameEntry[];
	    missing?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChineseLookupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.cleaned = source["cleaned"];
	        this.moedict = this.convertValues(source["moedict"], ChineseMoedictEntry);
	        this.cedict = this.convertValues(source["cedict"], ChineseCedictEntry);
	        this.bibleNames = this.convertValues(source["bibleNames"], BibleNameEntry);
	        this.missing = source["missing"];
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
	export class CollectionTopic {
	    tool: number;
	    number: number;
	    topic: string;
	    key: string;
	
	    static createFrom(source: any = {}) {
	        return new CollectionTopic(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tool = source["tool"];
	        this.number = source["number"];
	        this.topic = source["topic"];
	        this.key = source["key"];
	    }
	}
	export class FamilyPerson {
	    id: number;
	    name: string;
	    sex: string;
	    role: string;
	
	    static createFrom(source: any = {}) {
	        return new FamilyPerson(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	        this.role = source["role"];
	    }
	}
	export class FamilyGraph {
	    id: number;
	    name: string;
	    sex: string;
	    parents: FamilyPerson[];
	    spouses: FamilyPerson[];
	    children: FamilyPerson[];
	    siblings: FamilyPerson[];
	    siblings_same_father: FamilyPerson[];
	    siblings_same_mother: FamilyPerson[];
	
	    static createFrom(source: any = {}) {
	        return new FamilyGraph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	        this.parents = this.convertValues(source["parents"], FamilyPerson);
	        this.spouses = this.convertValues(source["spouses"], FamilyPerson);
	        this.children = this.convertValues(source["children"], FamilyPerson);
	        this.siblings = this.convertValues(source["siblings"], FamilyPerson);
	        this.siblings_same_father = this.convertValues(source["siblings_same_father"], FamilyPerson);
	        this.siblings_same_mother = this.convertValues(source["siblings_same_mother"], FamilyPerson);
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
	
	export class LXXAlignRow {
	    kind: string;
	    hebrewId: number;
	    hebrew: string;
	    hebrewGloss: string;
	    greekIds: number[];
	    greek: string[];
	    greekGloss: string[];
	
	    static createFrom(source: any = {}) {
	        return new LXXAlignRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.hebrewId = source["hebrewId"];
	        this.hebrew = source["hebrew"];
	        this.hebrewGloss = source["hebrewGloss"];
	        this.greekIds = source["greekIds"];
	        this.greek = source["greek"];
	        this.greekGloss = source["greekGloss"];
	    }
	}
	export class LXXMappedVerse {
	    chapter: number;
	    verse: number;
	
	    static createFrom(source: any = {}) {
	        return new LXXMappedVerse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chapter = source["chapter"];
	        this.verse = source["verse"];
	    }
	}
	export class LXXPair {
	    hebrew: number;
	    greek: number;
	    hebrewWord: string;
	    greekWord: string;
	
	    static createFrom(source: any = {}) {
	        return new LXXPair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hebrew = source["hebrew"];
	        this.greek = source["greek"];
	        this.hebrewWord = source["hebrewWord"];
	        this.greekWord = source["greekWord"];
	    }
	}
	export class LexiconHit {
	    topic: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new LexiconHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.topic = source["topic"];
	        this.label = source["label"];
	    }
	}
	export class LocationPin {
	    id: string;
	    name: string;
	    lat: number;
	    lng: number;
	
	    static createFrom(source: any = {}) {
	        return new LocationPin(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lng = source["lng"];
	    }
	}
	export class MorphCount {
	    morphology: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new MorphCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.morphology = source["morphology"];
	        this.count = source["count"];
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
	export class OriginalWordEntry {
	    language: string;
	    word: string;
	    lexeme: string;
	    transliteration?: string;
	    pronunciation?: string;
	    gloss?: string;
	    interlinear?: string;
	    chineseGloss?: string;
	    lexicalIds?: string[];
	    morphologies?: string[];
	    sources?: string[];
	    occCount: number;
	    matchedAs?: string;
	
	    static createFrom(source: any = {}) {
	        return new OriginalWordEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.word = source["word"];
	        this.lexeme = source["lexeme"];
	        this.transliteration = source["transliteration"];
	        this.pronunciation = source["pronunciation"];
	        this.gloss = source["gloss"];
	        this.interlinear = source["interlinear"];
	        this.chineseGloss = source["chineseGloss"];
	        this.lexicalIds = source["lexicalIds"];
	        this.morphologies = source["morphologies"];
	        this.sources = source["sources"];
	        this.occCount = source["occCount"];
	        this.matchedAs = source["matchedAs"];
	    }
	}
	export class OriginalPrefix {
	    word: string;
	    lexeme?: string;
	    transliteration?: string;
	    gloss?: string;
	    morphology?: string;
	    lexicalEntry?: string;
	
	    static createFrom(source: any = {}) {
	        return new OriginalPrefix(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word = source["word"];
	        this.lexeme = source["lexeme"];
	        this.transliteration = source["transliteration"];
	        this.gloss = source["gloss"];
	        this.morphology = source["morphology"];
	        this.lexicalEntry = source["lexicalEntry"];
	    }
	}
	export class OriginalLookupResult {
	    query: string;
	    cleaned: string;
	    language: string;
	    prefixes?: OriginalPrefix[];
	    entries: OriginalWordEntry[];
	    missing?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OriginalLookupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.cleaned = source["cleaned"];
	        this.language = source["language"];
	        this.prefixes = this.convertValues(source["prefixes"], OriginalPrefix);
	        this.entries = this.convertValues(source["entries"], OriginalWordEntry);
	        this.missing = source["missing"];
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
	export class RevGloss {
	    id: string;
	    word: string;
	
	    static createFrom(source: any = {}) {
	        return new RevGloss(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.word = source["word"];
	    }
	}
	export class ScopeEdge {
	    from: number;
	    to: number;
	    relationship: string;
	
	    static createFrom(source: any = {}) {
	        return new ScopeEdge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.relationship = source["relationship"];
	    }
	}
	export class ScopePerson {
	    id: number;
	    name: string;
	    sex: string;
	
	    static createFrom(source: any = {}) {
	        return new ScopePerson(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.sex = source["sex"];
	    }
	}
	export class ScopePeopleGraph {
	    people: ScopePerson[];
	    edges: ScopeEdge[];
	
	    static createFrom(source: any = {}) {
	        return new ScopePeopleGraph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.people = this.convertValues(source["people"], ScopePerson);
	        this.edges = this.convertValues(source["edges"], ScopeEdge);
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
	
	export class TransWord {
	    word: string;
	    count: number;
	    verses: string[];
	    lemmas: string[];
	    rare_count?: number;
	    stopword: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TransWord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.word = source["word"];
	        this.count = source["count"];
	        this.verses = source["verses"];
	        this.lemmas = source["lemmas"];
	        this.rare_count = source["rare_count"];
	        this.stopword = source["stopword"];
	    }
	}
	export class VocabLemma {
	    entry: string;
	    lexeme: string;
	    gloss: string;
	    count: number;
	    rare_count?: number;
	
	    static createFrom(source: any = {}) {
	        return new VocabLemma(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entry = source["entry"];
	        this.lexeme = source["lexeme"];
	        this.gloss = source["gloss"];
	        this.count = source["count"];
	        this.rare_count = source["rare_count"];
	    }
	}
	export class ScopeVocabulary {
	    top: VocabLemma[];
	    rare: VocabLemma[];
	    version: string;
	    matched: boolean;
	    translation_top: TransWord[];
	    translation_all: TransWord[];
	    translation_rare: TransWord[];
	
	    static createFrom(source: any = {}) {
	        return new ScopeVocabulary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.top = this.convertValues(source["top"], VocabLemma);
	        this.rare = this.convertValues(source["rare"], VocabLemma);
	        this.version = source["version"];
	        this.matched = source["matched"];
	        this.translation_top = this.convertValues(source["translation_top"], TransWord);
	        this.translation_all = this.convertValues(source["translation_all"], TransWord);
	        this.translation_rare = this.convertValues(source["translation_rare"], TransWord);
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
	
	
	export class StudyChip {
	    id: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new StudyChip(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	    }
	}
	export class StudyHit {
	    path: string;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new StudyHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.title = source["title"];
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
	
	export class WordNetSense {
	    definition: string;
	    examples?: string[];
	    synonyms?: string[];
	
	    static createFrom(source: any = {}) {
	        return new WordNetSense(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.definition = source["definition"];
	        this.examples = source["examples"];
	        this.synonyms = source["synonyms"];
	    }
	}
	export class WordNetEntry {
	    lemma: string;
	    pos: string;
	    pron?: string;
	    senses: WordNetSense[];
	
	    static createFrom(source: any = {}) {
	        return new WordNetEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lemma = source["lemma"];
	        this.pos = source["pos"];
	        this.pron = source["pron"];
	        this.senses = this.convertValues(source["senses"], WordNetSense);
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
	export class WordNetLookupResult {
	    query: string;
	    cleaned: string;
	    entries: WordNetEntry[];
	    bibleNames?: BibleNameEntry[];
	    missing?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WordNetLookupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.cleaned = source["cleaned"];
	        this.entries = this.convertValues(source["entries"], WordNetEntry);
	        this.bibleNames = this.convertValues(source["bibleNames"], BibleNameEntry);
	        this.missing = source["missing"];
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
	
	export class WordStudyBookCount {
	    book: number;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new WordStudyBookCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.book = source["book"];
	        this.count = source["count"];
	    }
	}
	export class WordStudyCount {
	    label: string;
	    count: number;
	    percent: number;
	
	    static createFrom(source: any = {}) {
	        return new WordStudyCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.count = source["count"];
	        this.percent = source["percent"];
	    }
	}
	export class WordStudyEquivalent {
	    language: string;
	    word: string;
	    lexeme?: string;
	    gloss?: string;
	    lexicalEntry?: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new WordStudyEquivalent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.word = source["word"];
	        this.lexeme = source["lexeme"];
	        this.gloss = source["gloss"];
	        this.lexicalEntry = source["lexicalEntry"];
	        this.count = source["count"];
	    }
	}
	export class WordStudyReport {
	    query: string;
	    language: string;
	    lexeme: string;
	    transliteration?: string;
	    pronunciation?: string;
	    gloss?: string;
	    chineseGloss?: string;
	    lexicalIds?: string[];
	    primaryId?: string;
	    totalCount: number;
	    otCount: number;
	    ntCount: number;
	    lxxCount: number;
	    translations: WordStudyCount[];
	    morphologies: WordStudyCount[];
	    books: WordStudyBookCount[];
	    equivalents?: WordStudyEquivalent[];
	    missing?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WordStudyReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.language = source["language"];
	        this.lexeme = source["lexeme"];
	        this.transliteration = source["transliteration"];
	        this.pronunciation = source["pronunciation"];
	        this.gloss = source["gloss"];
	        this.chineseGloss = source["chineseGloss"];
	        this.lexicalIds = source["lexicalIds"];
	        this.primaryId = source["primaryId"];
	        this.totalCount = source["totalCount"];
	        this.otCount = source["otCount"];
	        this.ntCount = source["ntCount"];
	        this.lxxCount = source["lxxCount"];
	        this.translations = this.convertValues(source["translations"], WordStudyCount);
	        this.morphologies = this.convertValues(source["morphologies"], WordStudyCount);
	        this.books = this.convertValues(source["books"], WordStudyBookCount);
	        this.equivalents = this.convertValues(source["equivalents"], WordStudyEquivalent);
	        this.missing = source["missing"];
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

export namespace deeplink {
	
	export class Link {
	    bible: string;
	    b: number;
	    c: number;
	    v: number;
	    hasPassage: boolean;
	    tool: string;
	    toolBible: string;
	    tb: number;
	    tc: number;
	    tv: number;
	    hasToolPassage: boolean;
	    query: string;
	    layout: number;
	    lang: string;
	    setDark: boolean;
	    dark: boolean;
	    setSync: boolean;
	    sync: boolean;
	    fontSize: number;
	    primaryColor: string;
	    secondaryColor: string;
	    negativeColor: string;
	
	    static createFrom(source: any = {}) {
	        return new Link(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bible = source["bible"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.hasPassage = source["hasPassage"];
	        this.tool = source["tool"];
	        this.toolBible = source["toolBible"];
	        this.tb = source["tb"];
	        this.tc = source["tc"];
	        this.tv = source["tv"];
	        this.hasToolPassage = source["hasToolPassage"];
	        this.query = source["query"];
	        this.layout = source["layout"];
	        this.lang = source["lang"];
	        this.setDark = source["setDark"];
	        this.dark = source["dark"];
	        this.setSync = source["setSync"];
	        this.sync = source["sync"];
	        this.fontSize = source["fontSize"];
	        this.primaryColor = source["primaryColor"];
	        this.secondaryColor = source["secondaryColor"];
	        this.negativeColor = source["negativeColor"];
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

export namespace install {
	
	export class AudioEstimate {
	    label: string;
	    module: string;
	    downloadBytes: number;
	    requiredBytes: number;
	    freeBytes: number;
	    enoughSpace: boolean;
	    installed: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioEstimate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.module = source["module"];
	        this.downloadBytes = source["downloadBytes"];
	        this.requiredBytes = source["requiredBytes"];
	        this.freeBytes = source["freeBytes"];
	        this.enoughSpace = source["enoughSpace"];
	        this.installed = source["installed"];
	        this.error = source["error"];
	    }
	}
	export class CustomAccessResult {
	    ok: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new CustomAccessResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.error = source["error"];
	    }
	}
	export class ModuleInfo {
	    category: string;
	    name: string;
	    targetRel: string;
	    zipRel: string;
	    sizeBytes: number;
	    installed: boolean;
	    core?: boolean;
	    custom?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ModuleInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category = source["category"];
	        this.name = source["name"];
	        this.targetRel = source["targetRel"];
	        this.zipRel = source["zipRel"];
	        this.sizeBytes = source["sizeBytes"];
	        this.installed = source["installed"];
	        this.core = source["core"];
	        this.custom = source["custom"];
	    }
	}
	export class Report {
	    changed: number;
	    seeded: number;
	    skipped: number;
	    errors: string[];
	    offline: boolean;
	    missing: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.changed = source["changed"];
	        this.seeded = source["seeded"];
	        this.skipped = source["skipped"];
	        this.errors = source["errors"];
	        this.offline = source["offline"];
	        this.missing = source["missing"];
	        this.message = source["message"];
	    }
	}

}

export namespace main {
	
	export class AgentLink {
	    kind: string;
	    book: number;
	    chapter: number;
	    verse: number;
	    url: string;
	    file_kind: string;
	    name: string;
	    text: string;
	    image: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentLink(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.book = source["book"];
	        this.chapter = source["chapter"];
	        this.verse = source["verse"];
	        this.url = source["url"];
	        this.file_kind = source["file_kind"];
	        this.name = source["name"];
	        this.text = source["text"];
	        this.image = source["image"];
	        this.path = source["path"];
	    }
	}
	export class AudioTrack {
	    verse: number;
	    label: string;
	    text: string;
	    url: string;
	    clips?: string[];
	
	    static createFrom(source: any = {}) {
	        return new AudioTrack(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.verse = source["verse"];
	        this.label = source["label"];
	        this.text = source["text"];
	        this.url = source["url"];
	        this.clips = source["clips"];
	    }
	}
	export class ChapterExport {
	    title: string;
	    markdown: string;
	    text: string;
	    headers: string[];
	    rows: string[][];
	    sheet: string;
	
	    static createFrom(source: any = {}) {
	        return new ChapterExport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.markdown = source["markdown"];
	        this.text = source["text"];
	        this.headers = source["headers"];
	        this.rows = source["rows"];
	        this.sheet = source["sheet"];
	    }
	}
	export class CollectionSearch {
	    entries: db.CollectionEntry[];
	    similar: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CollectionSearch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], db.CollectionEntry);
	        this.similar = source["similar"];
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
	export class JourneyPin {
	    x: number;
	    y: number;
	    n: number;
	
	    static createFrom(source: any = {}) {
	        return new JourneyPin(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	        this.n = source["n"];
	    }
	}
	export class JourneyPicture {
	    png: string;
	    width: number;
	    height: number;
	    pins: JourneyPin[];
	    tiles: boolean;
	
	    static createFrom(source: any = {}) {
	        return new JourneyPicture(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.png = source["png"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.pins = this.convertValues(source["pins"], JourneyPin);
	        this.tiles = source["tiles"];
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
	
	export class LocationArticle {
	    html: string;
	    name: string;
	    lat: number;
	    lng: number;
	
	    static createFrom(source: any = {}) {
	        return new LocationArticle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.html = source["html"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lng = source["lng"];
	    }
	}
	export class MapPlace {
	    id: string;
	    name: string;
	    lat: number;
	    lng: number;
	
	    static createFrom(source: any = {}) {
	        return new MapPlace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.lat = source["lat"];
	        this.lng = source["lng"];
	    }
	}
	export class StudySearch {
	    hits: db.StudyHit[];
	    similar: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StudySearch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hits = this.convertValues(source["hits"], db.StudyHit);
	        this.similar = source["similar"];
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
	export class VerseCompareRow {
	    bible: string;
	    text: string;
	    html: string;
	    chapter: number;
	    verse: number;
	
	    static createFrom(source: any = {}) {
	        return new VerseCompareRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bible = source["bible"];
	        this.text = source["text"];
	        this.html = source["html"];
	        this.chapter = source["chapter"];
	        this.verse = source["verse"];
	    }
	}
	export class WorkspaceDoc {
	    kind: string;
	    name: string;
	    text: string;
	    image: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceDoc(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.text = source["text"];
	        this.image = source["image"];
	        this.path = source["path"];
	    }
	}
	export class WorkspaceNode {
	    id: string;
	    label: string;
	    dir?: boolean;
	    children?: WorkspaceNode[];
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.dir = source["dir"];
	        this.children = this.convertValues(source["children"], WorkspaceNode);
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

export namespace notes {
	
	export class NoteHit {
	    key: string;
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new NoteHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.snippet = source["snippet"];
	    }
	}
	export class SyncReport {
	    uploaded: number;
	    downloaded: number;
	    removed: number;
	    conflicts: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uploaded = source["uploaded"];
	        this.downloaded = source["downloaded"];
	        this.removed = source["removed"];
	        this.conflicts = source["conflicts"];
	        this.error = source["error"];
	    }
	}
	export class SyncStatus {
	    configured: boolean;
	    connected: boolean;
	    message: string;
	    last_sync: string;
	    conflicts: number;
	
	    static createFrom(source: any = {}) {
	        return new SyncStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configured = source["configured"];
	        this.connected = source["connected"];
	        this.message = source["message"];
	        this.last_sync = source["last_sync"];
	        this.conflicts = source["conflicts"];
	    }
	}
	export class TopicNote {
	    name: string;
	    title: string;
	    rel_path: string;
	    snippet: string;
	
	    static createFrom(source: any = {}) {
	        return new TopicNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.title = source["title"];
	        this.rel_path = source["rel_path"];
	        this.snippet = source["snippet"];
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
	export class ReadingPassage {
	    ref: string;
	    b: number;
	    c: number;
	    v: number;
	    chapter_only: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ReadingPassage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.b = source["b"];
	        this.c = source["c"];
	        this.v = source["v"];
	        this.chapter_only = source["chapter_only"];
	    }
	}

}

export namespace staticdata {
	
	export class BibleEvent {
	    year: string;
	    event: string;
	    reference: string;
	    linked: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BibleEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.event = source["event"];
	        this.reference = source["reference"];
	        this.linked = source["linked"];
	    }
	}
	export class BibleName {
	    name: string;
	    meaning: string;
	
	    static createFrom(source: any = {}) {
	        return new BibleName(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.meaning = source["meaning"];
	    }
	}

}

export namespace tts {
	
	export class SpeakResult {
	    mode: string;
	    audioBase64?: string;
	    lang?: string;
	    engine?: string;
	    voice?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new SpeakResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.audioBase64 = source["audioBase64"];
	        this.lang = source["lang"];
	        this.engine = source["engine"];
	        this.voice = source["voice"];
	        this.error = source["error"];
	    }
	}

}

export namespace update {
	
	export class Status {
	    state: string;
	    sha: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.sha = source["sha"];
	    }
	}

}

