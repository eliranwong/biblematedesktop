const stops = new Map<string, () => void>()
let activeOwner = ''
let playGuardInstalled = false

function installPlayGuard() {
  if (playGuardInstalled || typeof document === 'undefined') return
  playGuardInstalled = true
  // Hard guard: whenever any <audio> element starts playing, pause all others immediately.
  document.addEventListener('play', (ev) => {
    const started = ev.target
    if (!(started instanceof HTMLAudioElement)) return
    document.querySelectorAll('audio').forEach((other) => {
      if (other !== started && !other.paused) {
        try {
          other.pause()
        } catch {}
      }
    })
  }, true)
}

export function bindAudioPlayer(id: string, stop: () => void) {
  installPlayGuard()
  stops.set(id, stop)
}

export function unbindAudioPlayer(id: string) {
  stops.delete(id)
  if (activeOwner === id) activeOwner = ''
}

export function isAudioOwner(id: string): boolean {
  return activeOwner === id
}

// Starting a recording replaces any other one that is still playing.
export function claimAudioPlayer(id: string) {
  installPlayGuard()
  activeOwner = id
  for (const [other, stop] of stops) {
    if (other !== id) stop()
  }
}
