// The legacy CSS loader can emit a literal newline before Vite's marker
// inside a single-quoted string. Repair only that marker and parse each
// SystemJS chunk before packaging it for browsers without module support.
import { readdirSync, readFileSync, writeFileSync } from "node:fs"
import { Script } from "node:vm"

const dir = new URL("../dist/assets/", import.meta.url)
for (const filename of readdirSync(dir)) {
  if (!filename.includes("-legacy-") || !filename.endsWith(".js")) continue
  const path = new URL(filename, dir)
  const code = readFileSync(path, "utf8")
  try {
    new Script(code, { filename })
  } catch (error) {
    const fixed = code.replace(/\r?\n(?=\/\*\$vite\$:\d+\*\/['"])/g, "\\n")
    if (fixed === code) throw error
    new Script(fixed, { filename })
    writeFileSync(path, fixed)
    console.log("Fixed legacy CSS string in", filename)
  }
}
