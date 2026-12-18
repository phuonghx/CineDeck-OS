# CineDeck website

Run `python site/build.py` with Python 3.9+ after changing the template, translations or public metadata. Commit the source and the generated `docs/` files together. GitHub Pages publishes that directory on main. Preview with `python -m http.server 8000 --bind 127.0.0.1 --directory docs`.

- English lives at the project root. Each other language has a static directory, a Markdown alternate, a canonical URL and reciprocal hreflang links. The remote tab labels come from the web app. Replace demo images with public, privacy-reviewed screenshots only.
- The site publishes [release metadata](../docs/release.json) and a [read-only API description](../docs/openapi.json). WebMCP reads the installation guide in supported browsers. No public tool has access to a projector.
- For a release, update the release metadata, checksums, labeled version links and API version. Run the generator and verify the links after deployment.
- The project permits search, citation, AI input and training crawls of the public website. This policy does not relicense the software or third-party materials.
- GitHub Pages hosts this site under /CineDeck-OS/. Project-level robots and discovery files are informational for clients that follow the HTML links. They do not configure the host root, DNS, custom HTTP headers or Accept-based content negotiation. The API catalog uses a JSON file with a .json suffix for static hosting. See [robots scope](https://developers.google.com/search/docs/crawling-indexing/robots/create-robots-txt), [Agent Skills discovery](https://github.com/cloudflare/agent-skills-discovery-rfc), [ARD](https://github.com/ards-project/ard-spec) and [WebMCP](https://developer.chrome.com/docs/modern-web-guidance/guides/webmcp/agentic-javascript-tools).
