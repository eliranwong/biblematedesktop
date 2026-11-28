export const originalBibleOrder = ['ORB', 'OIB', 'OPB', 'ODB', 'OLB']

const originalBibleLabels: Record<string, string> = {
  ORB: 'Original Reader',
  OIB: 'Interlinear',
  OPB: 'Parallel',
  ODB: 'Discourse',
  OLB: 'Literal',
}

export function chapterComparisonBibles(opts: {
  bibles: string[]
  mode?: string
  custom?: string[]
  active?: string
  primary?: string
  secondary?: string
}) {
  const installed = new Set(opts.bibles.filter((name) => !originalBibleOrder.includes(name)))
  const unique = (list: Array<string | undefined>) => {
    const out: string[] = []
    for (const name of list) {
      if (name && installed.has(name) && !out.includes(name)) out.push(name)
    }
    return out
  }
  if (opts.mode === 'custom') {
    const custom = unique(opts.custom || [])
    if (custom.length) {
      return opts.active && installed.has(opts.active) ? unique([opts.active, ...custom]) : custom
    }
  }
  const picked = unique([opts.active, opts.primary || 'NET', opts.secondary || 'KJV', 'OHGBi'])
  if (picked.length) return picked
  const first = [...installed][0]
  return first ? [first] : []
}

export function verseComparisonBibles(opts: {
  bibles: string[]
  mode?: string
  custom?: string[]
  active?: string
  primary?: string
}) {
  const installed = new Set(opts.bibles)
  const unique = (list: Array<string | undefined>) => {
    const out: string[] = []
    for (const name of list) {
      if (name && installed.has(name) && !out.includes(name)) out.push(name)
    }
    return out
  }
  if (opts.mode === 'custom') {
    const custom = unique(opts.custom || [])
    if (custom.length) return custom
  }
  return unique([opts.primary || 'NET', 'OHGBi', opts.active]).sort()
}

// searchableBible is the translation a verse search can query. Original readers
// display ORB, OIB, OPB, ODB, and OLB, whose words live in OHGB or OHGBi.
export function searchableBible(bible: string, installed: string[], fallback = 'NET') {
  const mapped: Record<string, string> = {
    OIB: 'OHGBi',
    ORB: 'OHGB',
    OPB: 'OHGB',
    ODB: 'OHGB',
    OLB: 'OHGB',
    BHS5: 'OHGB',
    OGNT: 'OHGB',
  }
  const target = mapped[bible] || bible
  if (installed.includes(target) && !originalBibleOrder.includes(target)) return target
  if (installed.includes(fallback) && !originalBibleOrder.includes(fallback)) return fallback
  return installed.find((name) => !originalBibleOrder.includes(name)) || fallback
}

export function readerTitle(bible: string) {
  return originalBibleOrder.includes(bible) ? bible : 'Bible'
}

export function bibleOptionLabel(code: string, names: Record<string, string> = {}) {
  if (originalBibleLabels[code]) return `${code} — ${originalBibleLabels[code]}`
  const name = names[code]
  return name && name !== code ? `${code} — ${name}` : code
}

export function groupedBibleOptions(bibles: string[], names: Record<string, string> = {}, needle = '') {
  const n = needle.trim().toLowerCase()
  const match = (code: string) => {
    if (!n) return true
    return code.toLowerCase().includes(n) || bibleOptionLabel(code, names).toLowerCase().includes(n)
  }
  const originals = originalBibleOrder.filter((c) => bibles.includes(c) && match(c))
  const translations = bibles.filter((c) => !originalBibleOrder.includes(c) && match(c)).sort()
  const groups: { label: string; options: { label: string; value: string }[] }[] = []
  if (originals.length) {
    groups.push({
      label: 'Original languages',
      options: originals.map((c) => ({ label: bibleOptionLabel(c, names), value: c })),
    })
  }
  if (translations.length) {
    groups.push({
      label: 'Translations',
      options: translations.map((c) => ({ label: bibleOptionLabel(c, names), value: c })),
    })
  }
  return groups
}
