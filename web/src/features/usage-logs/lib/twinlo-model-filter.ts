// Twinlo: the log page's model filter is a dropdown that also takes typed
// text. A model picked from the list (or typed in full) matches exactly; any
// other text matches model names that contain it. The server matches
// exactly unless the value holds %, so partial text is sent as %text%.

export function twinloModelFilterValue(
  input: string,
  models: readonly string[]
): string {
  const text = input.trim()
  if (!text || text.includes('%') || models.includes(text)) return text
  return `%${text}%`
}

// What the box shows for a filter value: the typed text, without the % the
// filter added around it.
export function twinloModelFilterText(value: string | undefined): string {
  const v = value ?? ''
  const inner = v.slice(1, -1)
  if (v.length > 2 && v.startsWith('%') && v.endsWith('%') && !inner.includes('%')) {
    return inner
  }
  return v
}
