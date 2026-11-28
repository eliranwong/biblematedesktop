// Typed bridge to Wails Go backend methods and runtime events

declare global {
  interface Window {
    go?: {
      main?: {
        App?: Record<string, (...args: any[]) => Promise<any>>
      }
    }
    runtime?: {
      EventsOn: (eventName: string, callback: (...data: any[]) => void) => () => void
      EventsOff: (eventName: string) => void
      WindowSetTitle?: (title: string) => void
    }
    emitEvent?: (name: string, args: any[]) => void
  }
}

export async function callGo<T = any>(method: string, ...args: any[]): Promise<T> {
  const fn = window.go?.main?.App?.[method]
  if (!fn) {
    throw new Error(`Wails Go method "${method}" is not available`)
  }
  return await fn(...args)
}

export function onGoEvent(eventName: string, cb: (...data: any[]) => void): () => void {
  if (window.runtime?.EventsOn) {
    return window.runtime.EventsOn(eventName, cb)
  }
  return () => {}
}
