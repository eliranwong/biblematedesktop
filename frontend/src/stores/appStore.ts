import { defineStore } from 'pinia'
import { Dark, setCssVar } from 'quasar'
import { callGo } from '../bridge/wails'

export interface TabItem {
  id: string
  label: string
  title: string // e.g. 'Bible', 'ORB', 'OIB', 'OPB', 'ODB', 'OLB', 'Commentary', 'Morphology', 'Xrefs', 'Treasury', 'CompareChapter', 'MultiTool', 'Verses', 'Lexicons', 'Dictionaries', 'Encyclopedias', 'Topics', 'Characters', 'Locations', 'Names', 'Maps', 'Relationships', 'Promises', 'Parallels', 'Chronology', 'Timelines', 'ReadingPlan', 'Books', 'Indexes', 'Summary', 'Analysis', 'Audio', 'Podcast', 'Notes', 'Notepad', 'Parousia', 'Chat', 'Partner', 'Agent', 'Workspace', 'API'
  bible?: string
  b: number
  c: number
  v: number
  query?: string
}

export const useAppStore = defineStore('app', {
  state: () => ({
    ready: false,
    mediaBaseURL: '',
    settings: {} as Record<string, any>,
    resources: {
      bibles: [] as string[],
      bible_names: {} as Record<string, string>,
      clauses: [] as string[],
      commentaries: [] as string[],
      commentary_names: {} as Record<string, string>,
      lexicons: [] as string[],
      books: [] as string[],
      topics: {} as Record<string, string>,
      dictionaries: {} as Record<string, string>,
      encyclopedias: {} as Record<string, string>,
      audio: [] as string[],
      podcasts: [] as string[],
      data_dir: '',
      data_available: false,
    },
    translations: {
      eng: {} as Record<string, string>,
      tc: {} as Record<string, string>,
      sc: {} as Record<string, string>,
    },
    booksData: {
      abbrev: {} as Record<string, Record<string, string[]>>,
      chapters: {} as Record<string, number>,
      verses: {} as Record<string, Record<string, number>>,
    },
    highlightPalette: {} as Record<string, any>,
    area1Tabs: [] as TabItem[],
    area2Tabs: [] as TabItem[],
    activeArea1Tab: 'tab1_1',
    activeArea2Tab: 'tab2_1',
    leftDrawerOpen: false,
    settingsDialogOpen: false,
    bibleSelectDialogOpen: false,
    bibleSelectTargetArea: 1 as 1 | 2,
    syncScrollEnabled: true,
    tabCounter1: 3,
    tabCounter2: 3,
  }),

  getters: {
    activeTab1(state): TabItem | undefined {
      return state.area1Tabs.find((t) => t.id === state.activeArea1Tab)
    },
    activeTab2(state): TabItem | undefined {
      return state.area2Tabs.find((t) => t.id === state.activeArea2Tab)
    },
    currentBible(state): string {
      const t = state.area1Tabs.find((x) => x.id === state.activeArea1Tab)
      return t?.bible || state.settings.primary_bible || 'NET'
    },
    currentBCV(state): { b: number; c: number; v: number } {
      const t = state.area1Tabs.find((x) => x.id === state.activeArea1Tab)
      return { b: t?.b || 1, c: t?.c || 1, v: t?.v || 1 }
    },
  },

  actions: {
    async init() {
      const [mediaBaseURL, settings, resources, translations, booksData, palette] = await Promise.all([
        callGo<string>('GetMediaBaseURL'),
        callGo('GetSettings'),
        callGo('GetResources'),
        callGo('GetTranslations'),
        callGo('GetBooksData'),
        callGo('GetHighlightPalette'),
      ])
      this.mediaBaseURL = mediaBaseURL || ''
      this.settings = settings
      this.resources = resources
      this.translations = translations
      this.booksData = booksData
      this.highlightPalette = palette

      this.applyTheme()

      const savedTabs1 = settings.tabs_state?.area1 as TabItem[] | undefined
      const savedTabs2 = settings.tabs_state?.area2 as TabItem[] | undefined
      if (savedTabs1 && savedTabs1.length > 0) {
        this.area1Tabs = savedTabs1
        this.activeArea1Tab = savedTabs1[0].id
        this.tabCounter1 = savedTabs1.length
      } else {
        const pb = settings.primary_bible || 'NET'
        this.area1Tabs = [
          { id: 'tab1_1', label: `${pb} Gen 1`, title: 'Bible', bible: pb, b: 1, c: 1, v: 1 },
          { id: 'tab1_2', label: 'ORB Gen 1', title: 'ORB', bible: 'ORB', b: 1, c: 1, v: 1 },
          { id: 'tab1_3', label: 'OIB Gen 1', title: 'OIB', bible: 'OIB', b: 1, c: 1, v: 1 },
        ]
      }
      if (savedTabs2 && savedTabs2.length > 0) {
        this.area2Tabs = savedTabs2
        this.activeArea2Tab = savedTabs2[0].id
        this.tabCounter2 = savedTabs2.length
      } else {
        this.area2Tabs = [
          { id: 'tab2_1', label: 'Commentary', title: 'Commentary', b: 1, c: 1, v: 1 },
          { id: 'tab2_2', label: 'AI Chat', title: 'Chat', b: 1, c: 1, v: 1 },
          { id: 'tab2_3', label: 'Search', title: 'Verses', b: 1, c: 1, v: 1 },
        ]
      }
      this.ready = true
    },

    t(key: string): string {
      const lang = this.settings.ui_language || 'eng'
      const dict = (this.translations as any)[lang] || this.translations.eng || {}
      return dict[key] || key
    },

    bookName(b: number, full = false): string {
      const lang = this.settings.ui_language || 'eng'
      const map = this.booksData.abbrev[lang] || this.booksData.abbrev.eng || {}
      const pair = map[String(b)] || this.booksData.abbrev.eng?.[String(b)]
      if (!pair || pair.length === 0) return `Book ${b}`
      return full && pair[1] ? pair[1] : pair[0]
    },

    applyTheme() {
      Dark.set(!!this.settings.dark_mode)
      if (this.settings.primary_color) setCssVar('primary', this.settings.primary_color)
      if (this.settings.secondary_color) setCssVar('secondary', this.settings.secondary_color)
      if (this.settings.negative_color) setCssVar('negative', this.settings.negative_color)
    },

    async saveSettings() {
      this.settings.tabs_state = {
        area1: this.area1Tabs,
        area2: this.area2Tabs,
      }
      this.applyTheme()
      await callGo('SaveSettings', this.settings)
    },

    async rescanResources() {
      this.resources = await callGo('RescanResources')
    },

    setLayout(mode: 1 | 2 | 3) {
      this.settings.layout = mode
      this.saveSettings()
    },

    swapLayout() {
      const cur = this.settings.layout || 2
      if (cur === 2) this.setLayout(1)
      else if (cur === 1) this.setLayout(3)
      else this.setLayout(2)
    },

    openInArea1(bible: string, b: number, c: number, v = 1, newTab = false) {
      const titleMap: Record<string, string> = {
        ORB: 'ORB',
        OIB: 'OIB',
        OPB: 'OPB',
        ODB: 'ODB',
        OLB: 'OLB',
      }
      const title = titleMap[bible] || 'Bible'
      const label = `${bible} ${this.bookName(b)} ${c}`
      if (newTab || this.area1Tabs.length === 0) {
        this.tabCounter1++
        const id = `tab1_${this.tabCounter1}`
        this.area1Tabs.push({ id, label, title, bible, b, c, v })
        this.activeArea1Tab = id
      } else {
        const idx = this.area1Tabs.findIndex((t) => t.id === this.activeArea1Tab)
        if (idx >= 0) {
          this.area1Tabs[idx] = { ...this.area1Tabs[idx], label, title, bible, b, c, v }
        }
      }
      if (this.settings.layout === 3) this.settings.layout = 2
      if (this.syncScrollEnabled) {
        const t2Idx = this.area2Tabs.findIndex((t) => t.id === this.activeArea2Tab)
        if (t2Idx >= 0) {
          const t2 = this.area2Tabs[t2Idx]
          const syncable = ['Bible', 'ORB', 'OIB', 'OPB', 'ODB', 'OLB', 'Commentary', 'Morphology', 'Xrefs', 'Treasury', 'CompareChapter', 'MultiTool', 'Indexes', 'Summary', 'Analysis', 'Audio', 'Podcast', 'Notes']
          if (syncable.includes(t2.title)) {
            const newLabel = ['Bible', 'ORB', 'OIB', 'OPB', 'ODB', 'OLB'].includes(t2.title)
              ? `${t2.bible || 'KJV'} ${this.bookName(b)} ${c}`
              : t2.label
            this.area2Tabs[t2Idx] = { ...t2, b, c, v, label: newLabel }
          }
        }
      }
      this.recordHistory(b, c, v, bible)
      this.saveSettings()
    },

    openInArea2(title: string, opts: Partial<TabItem> = {}, newTab = false) {
      const bcv = this.currentBCV
      const b = opts.b ?? bcv.b
      const c = opts.c ?? bcv.c
      const v = opts.v ?? bcv.v
      const label = opts.label || this.t(title)
      if (newTab || this.area2Tabs.length === 0) {
        this.tabCounter2++
        const id = `tab2_${this.tabCounter2}`
        this.area2Tabs.push({ id, label, title, b, c, v, bible: opts.bible, query: opts.query })
        this.activeArea2Tab = id
      } else {
        const idx = this.area2Tabs.findIndex((t) => t.id === this.activeArea2Tab)
        if (idx >= 0) {
          this.area2Tabs[idx] = {
            ...this.area2Tabs[idx],
            label,
            title,
            b,
            c,
            v,
            bible: opts.bible ?? this.area2Tabs[idx].bible,
            query: opts.query,
          }
        }
      }
      if (this.settings.layout === 1) this.settings.layout = 2
      this.saveSettings()
    },

    closeTab(area: 1 | 2, id: string) {
      if (area === 1) {
        if (this.area1Tabs.length <= 1) return
        const idx = this.area1Tabs.findIndex((t) => t.id === id)
        this.area1Tabs = this.area1Tabs.filter((t) => t.id !== id)
        if (this.activeArea1Tab === id && this.area1Tabs.length > 0) {
          this.activeArea1Tab = this.area1Tabs[Math.max(0, idx - 1)].id
        }
      } else {
        if (this.area2Tabs.length <= 1) return
        const idx = this.area2Tabs.findIndex((t) => t.id === id)
        this.area2Tabs = this.area2Tabs.filter((t) => t.id !== id)
        if (this.activeArea2Tab === id && this.area2Tabs.length > 0) {
          this.activeArea2Tab = this.area2Tabs[Math.max(0, idx - 1)].id
        }
      }
      this.saveSettings()
    },

    setVerseHighlight(b: number, c: number, v: number, color: string) {
      if (!this.settings.verse_highlights) this.settings.verse_highlights = {}
      const key = `${b}.${c}.${v}`
      if (!color) delete this.settings.verse_highlights[key]
      else this.settings.verse_highlights[key] = color
      this.saveSettings()
    },

    addBookmark(b: number, c: number, v: number) {
      if (!this.settings.bookmarks) this.settings.bookmarks = []
      const label = `${this.bookName(b)} ${c}:${v}`
      const exists = this.settings.bookmarks.some((x: any) => x.b === b && x.c === c && x.v === v)
      if (!exists) {
        this.settings.bookmarks.unshift({ b, c, v, label, ts: Date.now() })
        this.saveSettings()
      }
    },

    recordHistory(b: number, c: number, v: number, bible: string) {
      if (!this.settings.reading_history) this.settings.reading_history = []
      const label = `${bible} ${this.bookName(b)} ${c}:${v}`
      this.settings.reading_history = [
        { b, c, v, bible, label, ts: Date.now() },
        ...this.settings.reading_history.filter((x: any) => !(x.b === b && x.c === c && x.bible === bible)),
      ].slice(0, 50)
    },
  },
})
