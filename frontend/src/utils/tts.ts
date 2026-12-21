import { callGo } from '../bridge/wails'

export type EnglishAccent = 'american' | 'british'
export type ChineseAccent = 'mandarin' | 'cantonese'

const HAN_RE = /\p{Script=Han}/u

export function isChineseText(text: string): boolean {
  return HAN_RE.test(text)
}

interface SpeakResult {
  mode: 'wav' | 'native' | 'web' | 'error'
  audioBase64?: string
  lang?: string
  engine?: string
  voice?: string
  error?: string
}

let activeAudio: HTMLAudioElement | null = null

export function stopEnglishSpeech() {
  if (activeAudio) {
    try {
      activeAudio.pause()
      activeAudio.currentTime = 0
    } catch {}
    activeAudio = null
  }
  if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
    try {
      window.speechSynthesis.cancel()
    } catch {}
  }
}

function speakWeb(text: string, lang: string) {
  if (typeof window === 'undefined' || !('speechSynthesis' in window)) return
  try {
    window.speechSynthesis.cancel()
    const utter = new SpeechSynthesisUtterance(text)
    utter.lang = lang
    const voices = window.speechSynthesis.getVoices() || []
    const target = lang.toLowerCase()
    const exact = voices.find((v) => v.lang.toLowerCase() === target)
      || voices.find((v) => v.lang.toLowerCase().replace('_', '-') === target)
      || voices.find((v) => v.lang.toLowerCase().startsWith(target.slice(0, 2)))
    if (exact) utter.voice = exact
    window.speechSynthesis.speak(utter)
  } catch {}
}

export async function speakEnglish(text: string, accent?: string) {
  const clean = text.trim()
  if (!clean) return
  const normAccent: EnglishAccent = accent === 'british' ? 'british' : 'american'
  const lang = normAccent === 'british' ? 'en-GB' : 'en-US'
  stopEnglishSpeech()

  try {
    const res = await callGo<SpeakResult>('SpeakEnglish', clean, normAccent)
    if (res?.mode === 'wav' && res.audioBase64) {
      const audio = new Audio(`data:audio/wav;base64,${res.audioBase64}`)
      activeAudio = audio
      audio.onended = () => {
        if (activeAudio === audio) activeAudio = null
      }
      await audio.play()
      return
    }
    if (res?.mode === 'native') {
      return
    }
    speakWeb(clean, res?.lang || lang)
  } catch {
    speakWeb(clean, lang)
  }
}

export async function speakChinese(text: string, accent?: string) {
  const clean = text.trim()
  if (!clean) return
  const normAccent: ChineseAccent = accent === 'cantonese' ? 'cantonese' : 'mandarin'
  const lang = normAccent === 'cantonese' ? 'zh-HK' : 'zh-CN'
  stopEnglishSpeech()

  try {
    const res = await callGo<SpeakResult>('SpeakChinese', clean, normAccent)
    if (res?.mode === 'wav' && res.audioBase64) {
      const audio = new Audio(`data:audio/wav;base64,${res.audioBase64}`)
      activeAudio = audio
      audio.onended = () => {
        if (activeAudio === audio) activeAudio = null
      }
      await audio.play()
      return
    }
    if (res?.mode === 'native') {
      return
    }
    speakWeb(clean, res?.lang || lang)
  } catch {
    speakWeb(clean, lang)
  }
}

export async function speakText(text: string, englishAccent?: string, chineseAccent?: string) {
  if (isChineseText(text)) {
    return speakChinese(text, chineseAccent)
  }
  return speakEnglish(text, englishAccent)
}
