// Only public, static content. No device API or private network access.
(async function () {
  const manager = window.toolManager || document.modelContext || navigator.modelContext
  if (!manager?.registerTool) return
  const name = 'get_cinedeck_guide'
  const description = 'Read CineDeck installation requirements, release and guide links in the current page language. No device commands.'
  const properties = {
    title: 'CineDeck OS',
    description,
    inputSchema: { type: 'object', properties: {}, additionalProperties: false },
    annotations: { readOnlyHint: true }
  }
  const execute = async () => {
    const section = document.getElementById('setup')
    const content = [...section.querySelectorAll('p, a')].map(el =>
      el.href ? el.textContent + ' ' + el.href : el.textContent
    ).join('\n')
    return {content: [{ type: 'text', text: content }]}
  }
  const tool = window.toolManager
    ? { name, naturalLanguageProperties: properties, execute }
    : { name, ...properties, execute }
  await manager.registerTool(tool)
})().catch(error => console.warn('Optional WebMCP registration unavailable', error))
