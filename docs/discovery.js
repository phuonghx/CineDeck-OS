// Read-only public information. No projector connection or device commands.
(() => {
  const manager = [window.toolManager, document.modelContext, navigator.modelContext]
    .find(api => typeof api?.registerTool === 'function')
  if (!manager) return

  const manifest = new URL('release.json', document.currentScript.src)
  async function register(name, title, description, read) {
    const properties = {
      title, description,
      inputSchema: { type: 'object', properties: {}, additionalProperties: false },
      annotations: { readOnlyHint: true }
    }
    const execute = async () => {
      try {
        return { content: [{ type: 'text', text: await read() }] }
      } catch {
        return { isError: true, content: [{ type: 'text', text: 'Unable to load CineDeck metadata.' }] }
      }
    }
    const tool = manager === window.toolManager
      ? { name, naturalLanguageProperties: properties, execute }
      : { name, ...properties, execute }
    try {
      await manager.registerTool(tool)
    } catch (error) {
      console.warn('Optional WebMCP registration unavailable', name, error)
    }
  }

  register('get_cinedeck_guide', 'CineDeck OS',
    'Read installation requirements and guide links in the current page language.', () =>
      [...document.querySelectorAll('#setup p, #setup a')].map(el =>
        el.href ? el.textContent + ' ' + el.href : el.textContent
      ).join('\n')
  )
  register('get_cinedeck_release', 'CineDeck downloads',
    'Read the published version, supported languages, asset URLs and SHA-256 hashes without downloading binaries.',
    async () => {
      const response = await fetch(manifest)
      if (!response.ok) throw new Error('Release metadata unavailable')
      return JSON.stringify(await response.json())
    }
  )
})()
