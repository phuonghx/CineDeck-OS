"""Build localized static GitHub Pages. Run with Python 3.9+ from any folder."""
from pathlib import Path
from string import Template
from html import escape
import json
import hashlib

HERE = Path(__file__).resolve().parent
DOCS = HERE.parent / 'docs'
ROOT = 'https://phuonghx.github.io/CineDeck-OS/'
REPO = 'https://github.com/phuonghx/CineDeck-OS'
locales = json.loads((HERE / 'locales.json').read_text('utf-8'))
remote = (HERE.parent / 'remote/web/languages.js').read_text('utf-8')
messages = json.loads(remote.split('=', 1)[1].strip().rstrip(';'))
assert set(locales) == set(messages)
release = json.loads((DOCS / 'release.json').read_text('utf-8'))
assert set(release['languages']) == set(locales)
apk = next(a for a in release['assets'] if a['name'].endswith('.apk'))
service = next(a for a in release['assets'] if a['name'].startswith('cinedeck-remote-'))
init = next(a for a in release['assets'] if a['name'] == 'cinedeck_remote.rc')
checksums = next(a for a in release['assets'] if a['name'] == 'SHA256SUMS.txt')
og = dict(en='en_US', vi='vi_VN', zh='zh_CN', ja='ja_JP', ko='ko_KR',
          es='es_ES', fr='fr_FR', de='de_DE', pt='pt_BR', th='th_TH')
template = Template((HERE / 'template.html').read_text('utf-8'))
paths = {lang: '' if lang == 'en' else lang + '/' for lang in locales}
urls = {lang: ROOT + path for lang, path in paths.items()}
alternates = '\n'.join(f'<link rel="alternate" hreflang="{lang}" href="{url}">'
                        for lang, url in {**urls, 'x-default': ROOT}.items())

# Invalidate cached CSS and JS when deploying a new template.
assets = {file.split('.')[0]: file + '?v=' + hashlib.sha256((DOCS / file).read_bytes()).hexdigest()[:10]
          for file in ('style.css', 'discovery.js', 'gallery.js')}
for lang, labels in locales.items():
    assert labels.keys() == locales['en'].keys() and all(labels.values())
    labels = dict(labels, intro=labels['intro'].format(remoteVersion=release['remoteVersion']))
    base = './' if lang == 'en' else '../'
    current = ' aria-current="page"'
    menu = ''.join(f'<a lang="{key}" hreflang="{key}" href="{base}{paths[key]}"{current if key == lang else ""}>{item["native"]}</a>'
                   for key, item in locales.items())
    schema = {
        '@context': 'https://schema.org', '@type': 'SoftwareSourceCode',
        'name': 'CineDeck OS', 'url': urls[lang], 'codeRepository': REPO,
        'programmingLanguage': ['Kotlin', 'Go', 'JavaScript'],
        'description': labels['description'], 'inLanguage': lang,
        'version': release['version'].lstrip('v'),
        'author': {'@type': 'Person', 'name': 'phuonghx', 'url': 'https://github.com/phuonghx'},
        'license': REPO + '/blob/main/LICENSE', 'image': ROOT + 'assets/share.png',
        'targetProduct': {'@type': 'SoftwareApplication', 'name': 'CineDeck',
            'operatingSystem': 'Android 8.0+', 'applicationCategory': 'UtilitiesApplication',
            'inLanguage': list(locales), 'screenshot': ROOT + 'assets/home.png',
            'downloadUrl': apk['url'], 'softwareVersion': release['launcherVersion'].lstrip('v'),
            'description': labels['android'], 'fileSize': '71 KiB',
            'releaseNotes': release['release'], 'isAccessibleForFree': True,
            'license': REPO + '/blob/main/LICENSE', 'image': ROOT + 'assets/icon.svg'}
    }
    translation = {key: messages[lang][key] for key in ('remote', 'pad', 'keys', 'system')}
    guide = 'README.vi.md' if lang == 'vi' else 'README.md'
    prefix, ext = ('', 'png') if lang == 'en' else ('screens/' + lang + '-', 'webp')
    thumb = '-520.webp' if lang == 'en' else '.webp'
    for view in ('remote', 'trackpad', 'keyboard', 'apps'):
        assert (DOCS / 'assets' / (prefix + view + '.' + ext)).is_file()
        assert (DOCS / 'assets' / (prefix + view + thumb)).is_file()
    og_links = '\n'.join(f'<meta property="og:locale:alternate" content="{v}">'
                          for key, v in og.items() if key != lang)
    html = template.substitute(
        {**assets, **{k: escape(v) for k, v in {**labels, **translation}.items()}},
        apkUrl=apk['url'], serviceUrl=service['url'], initUrl=init['url'],
        launcherVersion=release['launcherVersion'], remoteVersion=release['remoteVersion'],
        releaseUrl=release['release'], checksums=checksums['url'], version=release['version'], thumb=thumb,
        ogLocale=og[lang], ogAlternates=og_links, prefix=prefix, ext=ext, lang=lang, code=lang.upper(), root=ROOT, base=base, url=urls[lang],
        repo=REPO, alternates=alternates, menu=menu, schema=json.dumps(schema, ensure_ascii=False),
        readme=REPO + '/blob/main/' + guide, tailscale=REPO + '/blob/main/tailscale/' + guide)
    folder = DOCS / paths[lang]
    folder.mkdir(exist_ok=True)
    (folder / 'index.html').write_bytes(html.encode())
    markdown = [
        '# CineDeck OS · ' + labels['title'], labels['lead'],
        f"[{labels['download']}]({release['release']}) · [{labels['preview']}]({urls[lang]}#preview)",
        f"Android 8+ · APK {release['launcherVersion']} · 71 KiB · "
        f"[SHA-256]({checksums['url']})",
        f"[{translation['remote']} {release['remoteVersion']} · ARMv7]({service['url']}) · "
        f"[cinedeck_remote.rc]({init['url']}) · [APK {release['launcherVersion']}]({apk['url']})",
        f"![{labels['screen']}]({ROOT}assets/home.png)",
        '## ' + labels['phoneTitle'], labels['intro'],
        *(f"- **{translation[key]}** — {labels[text]}" for key, text in
          [('remote', 'direction'), ('pad', 'pointer'), ('keys', 'typing'), ('system', 'controls')]),
        '## ' + labels['focusTitle'], labels['focus'],
        '## ' + labels['before'], labels['android'], labels['arm'],
        f"[{labels['guide']}]({REPO}/blob/main/{guide})",
        f"[Tailscale]({REPO}/blob/main/tailscale/{guide})",
        f"[{labels['license']}]({REPO}/blob/main/LICENSE) · © phuonghx",
    ]
    (folder / 'index.md').write_bytes(('\n\n'.join(markdown) + '\n').encode())

# Keep image links discoverable even when the gallery is not executed.
entries = []
for lang, url in urls.items():
    images = ['home.png', 'languages.png']
    images += [f'{view}.png' if lang == 'en' else f'screens/{lang}-{view}.webp'
               for view in ('remote', 'trackpad', 'keyboard', 'apps')]
    entries.extend(['  <url>', f'    <loc>{url}</loc>'])
    for image in images:
        entries.append(f'    <image:image><image:loc>{ROOT}assets/{image}</image:loc></image:image>')
    entries.append('  </url>')
(DOCS / 'sitemap.xml').write_bytes((
    '<?xml version="1.0" encoding="UTF-8"?>\n'
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" '
    'xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">\n'
    + '\n'.join(entries) + '\n</urlset>\n').encode())


# llms.txt is a directory of public content, not a grant of device access.
directory = [
    '# CineDeck OS', '',
    '> Android TV launcher and optional projector web remote by phuonghx. '
    'Personal and non-commercial use with attribution.', '',
    '## Localized guides', '',
    *(f"- [{labels['native']}]({urls[lang]}index.md): {labels['title']}"
      for lang, labels in locales.items()), '',
    (HERE / 'resources.md').read_text('utf-8').strip(), ''
]
(DOCS / 'llms.txt').write_bytes('\n'.join(directory).encode())


def publish_json(name, payload):
    dest = DOCS / '.well-known' / name
    dest.parent.mkdir(exist_ok=True, parents=True)
    dest.write_bytes((json.dumps(payload, indent=2) + '\n').encode())


skill = 'cinedeck-compatibility'
guide_data = (HERE / 'guide.md').read_bytes().replace(b'\r\n', b'\n')
skill_path = f'.well-known/agent-skills/{skill}/SKILL.md'
(DOCS / skill_path).parent.mkdir(exist_ok=True, parents=True)
(DOCS / skill_path).write_bytes(guide_data)
publish_json('agent-skills/index.json', {
    '$schema': 'https://schemas.agentskills.io/discovery/0.2.0/schema.json',
    'skills': [{
        'name': skill, 'type': 'skill-md',
        'description': 'Check CineDeck launcher and phone remote requirements.',
        'url': '/CineDeck-OS/' + skill_path,
        'digest': 'sha256:' + hashlib.sha256(guide_data).hexdigest()
    }]
})
publish_json('api-catalog.json', {'linkset': [{
    'anchor': ROOT + 'release.json',
    'service-desc': [{'href': ROOT + 'openapi.json', 'type': 'application/json'}],
    'service-doc': [{'href': ROOT + 'index.md', 'type': 'text/markdown'}]
}]})
publish_json('ai-catalog.json', {'specVersion': '1.0', 'entries': [
    {'identifier': 'urn:air:phuonghx.github.io:cinedeck:compatibility',
     'type': 'text/markdown', 'url': ROOT + skill_path,
     'displayName': 'CineDeck compatibility guide',
     'representativeQueries': ['Can my Android TV run CineDeck?', 'Does the launcher require root?']},
    {'identifier': 'urn:air:phuonghx.github.io:cinedeck:release',
     'type': 'application/json', 'url': ROOT + 'openapi.json',
     'displayName': 'CineDeck public release metadata API',
     'representativeQueries': ['Where is the latest APK?', 'How do I verify a CineDeck download?']}
]})
