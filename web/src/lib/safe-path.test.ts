import { describe, expect, it } from "vitest"

import { safePath } from "./safe-path"

describe("safePath", () => {
  it("aceita caminho do próprio Kova", () => {
    expect(safePath("/convite/abc")).toBe("/convite/abc")
    expect(safePath("/")).toBe("/")
  })

  it("recusa outro site e lixo", () => {
    for (const bad of ["//site.com", "/\\site.com", "https://site.com", "site.com", "", undefined, ["/casa"]]) {
      expect(safePath(bad)).toBe("/")
    }
  })
})
