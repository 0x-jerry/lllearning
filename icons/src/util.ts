import { rm } from "node:fs/promises"

export const goKeywords = new Set([
  "break", "default", "func", "interface", "select",
  "case", "defer", "go", "map", "struct",
  "chan", "else", "goto", "package", "switch",
  "const", "fallthrough", "if", "range", "type",
  "continue", "for", "import", "return", "var",
])

export function goRaw(value: string): string {
  if (value.includes("`")) throw new Error("Go raw string contains a backtick")
  return "`" + value + "`"
}

// Windows can briefly hold generated files open while scanning them.
export async function removeGenerated(path: string): Promise<void> {
  for (let attempt = 0; attempt < 5; attempt++) {
    try {
      await rm(path)
      return
    } catch (error) {
      if (attempt === 4) throw error
      await Bun.sleep(20 * (attempt + 1))
    }
  }
}
