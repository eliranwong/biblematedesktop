export type PrintScope = 'bible' | 'tool' | 'both'

export interface PrintSection {
  title: string
  panel: HTMLElement
}

function activePanelForArea(area: 1 | 2): HTMLElement | null {
  const root = document.querySelector(`[data-bm-area="${area}"]`)
  if (!root) return null
  if (area === 2) {
    const kept = root.querySelector<HTMLElement>('.absolute-full[aria-hidden="false"]')
    if (kept) return kept
  }
  const panels = Array.from(root.querySelectorAll<HTMLElement>('.q-tab-panel'))
  return panels.find((el) => el.offsetParent !== null) || panels[0] || null
}

function clonePrintablePanel(panel: HTMLElement): HTMLElement {
  const clone = panel.cloneNode(true) as HTMLElement

  // Convert live canvases (charts, maps) into static images before detaching.
  const srcCanvases = Array.from(panel.querySelectorAll('canvas'))
  const dstCanvases = Array.from(clone.querySelectorAll('canvas'))
  srcCanvases.forEach((canvas, idx) => {
    const target = dstCanvases[idx]
    if (!target) return
    try {
      const img = document.createElement('img')
      img.src = canvas.toDataURL('image/png')
      img.className = 'bm-print-canvas'
      img.style.maxWidth = '100%'
      img.style.height = 'auto'
      target.replaceWith(img)
    } catch {
      target.remove()
    }
  })

  // Preserve textarea text (e.g., Notes edit mode) as readable preformatted text.
  const srcTextareas = Array.from(panel.querySelectorAll('textarea'))
  const dstTextareas = Array.from(clone.querySelectorAll('textarea'))
  srcTextareas.forEach((ta, idx) => {
    const target = dstTextareas[idx]
    if (!target) return
    const pre = document.createElement('pre')
    pre.className = 'bm-print-pre'
    pre.textContent = ta.value || ''
    const field = target.closest('.q-field')
    if (field) field.replaceWith(pre)
    else target.replaceWith(pre)
  })

  // Strip interactive UI chrome.
  const removeSelectors = [
    '.q-btn',
    '.q-btn-group',
    '.q-btn-toggle',
    '.q-field',
    '.q-toolbar',
    '.q-tabs',
    '.q-tab-panels__arrows',
    '.bm-tabbar',
    '.q-menu',
    '.q-tooltip',
    '.q-spinner',
    '.q-linear-progress',
    '.q-resize-observer',
    'button',
    'input',
    'select',
  ]
  clone.querySelectorAll(removeSelectors.join(', ')).forEach((el) => el.remove())

  return clone
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

function collectStyleTags(): string {
  return Array.from(document.querySelectorAll('link[rel="stylesheet"], style'))
    .map((node) => node.outerHTML)
    .join('\n')
}

const PRINT_OVERRIDE_CSS = `
@page {
  margin: 15mm;
}
html, body {
  background: #ffffff !important;
  color: #111111 !important;
  height: auto !important;
  min-height: 0 !important;
  overflow: visible !important;
  margin: 0;
  padding: 0;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  font-size: 13px;
  line-height: 1.55;
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
}
body.body--dark, .body--dark {
  background: #ffffff !important;
  color: #111111 !important;
  --q-dark: #ffffff;
  --q-dark-page: #ffffff;
}
.bm-print-root,
.bm-print-section,
.bm-print-body,
.bm-print-body * {
  color: #111111 !important;
  background-color: transparent !important;
}
.bm-print-root a {
  color: #1a56db !important;
  text-decoration: underline;
}
.bm-print-section + .bm-print-section {
  margin-top: 24px;
  padding-top: 18px;
  border-top: 2px solid #cccccc;
}
.bm-print-header {
  margin: 0 0 12px 0;
  padding-bottom: 6px;
  border-bottom: 1px solid #d0d0d0;
  font-size: 16px;
  font-weight: 700;
  color: #111111 !important;
}
.bm-print-body .full-height,
.bm-print-body .fit,
.bm-print-body .scroll,
.bm-print-body .col,
.bm-print-body .absolute-full,
.bm-print-body .q-scrollarea,
.bm-print-body .q-scrollarea__container,
.bm-print-body .q-scrollarea__content,
.bm-print-body .q-tab-panel,
.bm-print-body .q-panel {
  position: static !important;
  height: auto !important;
  max-height: none !important;
  min-height: 0 !important;
  overflow: visible !important;
  width: auto !important;
}
.bm-print-body .q-card,
.bm-print-body .q-list--bordered {
  border-color: #d8d8d8 !important;
  box-shadow: none !important;
}
.bm-print-body h1,
.bm-print-body h2,
.bm-print-body h3,
.bm-print-body h4 {
  break-after: avoid;
  page-break-after: avoid;
}
.bm-print-body vid,
.bm-print-body tr,
.bm-print-body .q-card,
.bm-print-body .bm-print-canvas {
  break-inside: avoid;
  page-break-inside: avoid;
}
.bm-print-pre {
  white-space: pre-wrap;
  word-break: break-word;
  font-family: inherit;
  font-size: 13px;
  line-height: 1.55;
  margin: 0;
}
.bm-print-body table {
  border-collapse: collapse;
  width: 100%;
}
.bm-print-body th,
.bm-print-body td {
  border: 1px solid #d0d0d0;
  padding: 4px 8px;
}
`

export function printSections(sections: PrintSection[]): boolean {
  if (!sections.length) return false

  const iframe = document.createElement('iframe')
  iframe.setAttribute('aria-hidden', 'true')
  iframe.style.position = 'fixed'
  iframe.style.right = '0'
  iframe.style.bottom = '0'
  iframe.style.width = '0'
  iframe.style.height = '0'
  iframe.style.border = '0'
  iframe.style.opacity = '0'
  document.body.appendChild(iframe)

  const doc = iframe.contentDocument
  const win = iframe.contentWindow
  if (!doc || !win) {
    iframe.remove()
    return false
  }

  const styles = collectStyleTags()
  doc.open()
  doc.write(`<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8" />
  <title>${escapeHtml(sections.map((s) => s.title).join(' — '))}</title>
  ${styles}
  <style>${PRINT_OVERRIDE_CSS}</style>
</head>
<body>
  <div class="bm-print-root"></div>
</body>
</html>`)
  doc.close()

  const root = doc.querySelector('.bm-print-root')
  if (!root) {
    iframe.remove()
    return false
  }

  for (const sec of sections) {
    const wrapper = doc.createElement('section')
    wrapper.className = 'bm-print-section'

    const header = doc.createElement('h1')
    header.className = 'bm-print-header'
    header.textContent = sec.title
    wrapper.appendChild(header)

    const body = doc.createElement('div')
    body.className = 'bm-print-body'
    body.appendChild(doc.importNode(clonePrintablePanel(sec.panel), true))
    wrapper.appendChild(body)

    root.appendChild(wrapper)
  }

  const cleanup = () => {
    window.setTimeout(() => iframe.remove(), 300)
  }

  win.addEventListener('afterprint', cleanup, { once: true })
  window.setTimeout(() => {
    try {
      win.focus()
      win.print()
    } finally {
      window.setTimeout(() => iframe.remove(), 60000)
    }
  }, 60)

  return true
}

export function printActiveArea(
  scope: PrintScope,
  captions: { bible: string; tool: string },
): boolean {
  const sections: PrintSection[] = []
  if (scope === 'bible' || scope === 'both') {
    const panel = activePanelForArea(1)
    if (panel) sections.push({ title: captions.bible, panel })
  }
  if (scope === 'tool' || scope === 'both') {
    const panel = activePanelForArea(2)
    if (panel) sections.push({ title: captions.tool, panel })
  }
  return printSections(sections)
}
