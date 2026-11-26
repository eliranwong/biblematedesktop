import { useAppStore } from '../stores/appStore'

export function setupGlobalBibleEvents(onVerseContextMenu?: (b: number, c: number, v: number) => void) {
  const store = useAppStore()

  window.emitEvent = (name: string, args: any[]) => {
    switch (name) {
      case 'bcv': {
        const [b, c, v] = args.map(Number)
        if (b > 0 && c > 0) {
          store.openInArea1(store.currentBible, b, c, v || 1)
        }
        break
      }
      case 'lex':
      case 'wd': {
        const entry = String(args[0] || '')
        store.openInArea2('Lexicons', { query: entry, label: `Lexicon: ${entry}` })
        break
      }
      case 'morph': {
        const query = String(args[0] || '')
        store.openInArea2('Verses', { query, label: `Search: ${query}` })
        break
      }
      case 'cr': {
        const [b, c, v] = args.map(Number)
        store.openInArea2('Xrefs', { b, c, v: v || 1, label: 'Cross References' })
        break
      }
      case 'note': {
        const [b, c, v] = args.map(Number)
        store.openInArea2('Notes', { b, c, v: v || 1, label: 'Notes' })
        break
      }
      case 'luV1':
      case 'luV2':
      case 'luV': {
        const bcv = store.currentBCV
        const v = Number(args[0] || 1)
        if (onVerseContextMenu) onVerseContextMenu(bcv.b, bcv.c, v)
        break
      }
    }
  }

  // Also bind legacy global functions used inside SQLite HTML blobs
  ;(window as any).bcv = (b: number, c: number, v: number) => window.emitEvent?.('bcv', [b, c, v])
  ;(window as any).luV = (v: number) => window.emitEvent?.('luV', [v])
  ;(window as any).lex = (s: string) => window.emitEvent?.('lex', [s])
  ;(window as any).cr = (b: number, c: number, v: number) => window.emitEvent?.('cr', [b, c, v])
}

export function scrollToVerse(verseId: string) {
  const el = document.getElementById(verseId)
  if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    el.classList.add('verse-flash')
    setTimeout(() => el.classList.remove('verse-flash'), 1800)
  }
}
