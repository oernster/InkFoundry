// Light or dark: as the system says until the user chooses, then as they chose.

import { useLayoutEffect, useState } from 'react'

export type Theme = 'light' | 'dark'

const KEPT = 'theme'

function first(): Theme {
  const kept = localStorage.getItem(KEPT)
  if (kept === 'light' || kept === 'dark') return kept
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function useTheme(): [Theme, () => void] {
  const [theme, set] = useState(first)
  useLayoutEffect(() => {
    document.documentElement.dataset.theme = theme
  }, [theme])
  return [
    theme,
    () => {
      const next = theme === 'dark' ? 'light' : 'dark'
      localStorage.setItem(KEPT, next)
      set(next)
    },
  ]
}
