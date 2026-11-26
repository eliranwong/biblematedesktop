import { useAppStore } from '../stores/appStore'

export function initOriginalHighlightListeners() {
  const store = useAppStore()

  const applyHighlight = (el: HTMLElement, active: boolean) => {
    const dark = !!store.settings.dark_mode
    let id = ''
    if (el.id && el.id.startsWith('w')) {
      id = el.id.slice(1)
    }
    let cl = ''
    let sn = ''
    el.classList.forEach((c) => {
      if (!cl && /^ch?\d+$/.test(c)) cl = c.slice(1)
      else if (!sn && /^GE?\d+$/.test(c)) sn = c.slice(1)
    })

    if (cl) {
      document.querySelectorAll(`.c${cl}`).forEach((node) => {
        ;(node as HTMLElement).style.backgroundColor = active ? (dark ? '#d48f28' : 'PAPAYAWHIP') : ''
      })
    }
    if (sn) {
      document.querySelectorAll(`.G${sn}`).forEach((node) => {
        ;(node as HTMLElement).style.backgroundColor = active ? (dark ? '#5d85fc' : '#E7EDFF') : ''
      })
    }
    if (id) {
      let selector = `[id="w${id}"]`
      if (/^\d+$/.test(id)) {
        const padded = id.padStart(6, '0')
        const unpadded = String(parseInt(id, 10))
        if (padded !== unpadded) selector = `[id="w${padded}"], [id="w${unpadded}"]`
      }
      document.querySelectorAll(selector).forEach((node) => {
        ;(node as HTMLElement).style.backgroundColor = active ? (dark ? '#5a64b0' : '#C9CFFF') : ''
      })
    }
  }

  ;(window as any).hl1 = (id: string, cl: string, sn: string) => {
    const dark = !!store.settings.dark_mode
    if (cl) document.querySelectorAll(`.c${cl}`).forEach((n) => { (n as HTMLElement).style.backgroundColor = dark ? '#d48f28' : 'PAPAYAWHIP' })
    if (sn) document.querySelectorAll(`.G${sn}`).forEach((n) => { (n as HTMLElement).style.backgroundColor = dark ? '#5d85fc' : '#E7EDFF' })
    if (id) document.querySelectorAll(`[id="w${id}"]`).forEach((n) => { (n as HTMLElement).style.backgroundColor = dark ? '#5a64b0' : '#C9CFFF' })
  }
  ;(window as any).hl0 = (id: string, cl: string, sn: string) => {
    if (cl) document.querySelectorAll(`.c${cl}`).forEach((n) => { (n as HTMLElement).style.backgroundColor = '' })
    if (sn) document.querySelectorAll(`.G${sn}`).forEach((n) => { (n as HTMLElement).style.backgroundColor = '' })
    if (id) document.querySelectorAll(`[id="w${id}"]`).forEach((n) => { (n as HTMLElement).style.backgroundColor = '' })
  }

  document.addEventListener('mouseover', (e) => {
    const el = (e.target as HTMLElement)?.closest?.('heb[id], grk[id], en[id], zh[id], eng[class]') as HTMLElement | null
    if (!el || el.hasAttribute('onmouseover')) return
    if (e.relatedTarget && el.contains(e.relatedTarget as Node)) return
    applyHighlight(el, true)
  })

  document.addEventListener('mouseout', (e) => {
    const el = (e.target as HTMLElement)?.closest?.('heb[id], grk[id], en[id], zh[id], eng[class]') as HTMLElement | null
    if (!el || el.hasAttribute('onmouseout')) return
    if (e.relatedTarget && el.contains(e.relatedTarget as Node)) return
    applyHighlight(el, false)
  })
}
