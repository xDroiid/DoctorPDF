"use client"

import * as React from "react"
import { Moon, Sun } from "lucide-react"
import { useTheme } from "next-themes"

export function ThemeToggle() {
  const { setTheme, theme } = useTheme()

  return (
    <button
      onClick={() => setTheme(theme === "light" ? "dark" : "light")}
      className="relative p-2 rounded-full glass hover:bg-primary/20 transition-colors flex items-center justify-center overflow-hidden"
    >
      <Sun className="h-5 w-5 transition-all dark:-translate-y-10 dark:opacity-0" />
      <Moon className="absolute h-5 w-5 transition-all translate-y-10 opacity-0 dark:translate-y-0 dark:opacity-100" />
      <span className="sr-only">Toggle theme</span>
    </button>
  )
}
