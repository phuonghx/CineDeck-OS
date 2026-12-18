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
template = Template((HERE / 'template.html').read_text('utf-8'))
paths = {lang: '' if lang == 'en' else lang + '/' for lang in locales}
urls = {lang: ROOT + path for lang, path in paths.items()}
alternates = '\n'.join(f'<link rel="alternate" hreflang="{lang}" href="{url}">'
                        for lang, url in {**urls, 'x-default': ROOT}.items())

for lang, labels in locales.items():
    assert labels.keys() == locales['en'].keys() and all(labels.values())
    base = './' if lang == 'en' else '../'
    menu = ''.join(f'<a lang="{key}" hreflang="{key}" href="{base}{paths[key]}">{item["native"]}</a>'
                   for key, item in locales.items())
    schema = {
        '@context': 'https://schema.org', '@type': 'SoftwareSourceCode',
        'name': 'CineDeck OS', 'url': urls[lang], 'codeRepository': REPO,
        'programmingLanguage': ['Kotlin', 'Go', 'JavaScript'],
        'description': labels['lead'], 'inLanguage': lang,
        'author': {'@type': 'Person', 'name': 'phuonghx', 'url': 'https://github.com/phuonghx'},
        'license': REPO + '/blob/main/LICENSE', 'image': ROOT + 'assets/share.png',
        'targetProduct': {'@type': 'SoftwareApplication', 'name': 'CineDeck',
            'operatingSystem': 'Android 8.0+', 'applicationCategory': 'UtilitiesApplication',
            'inLanguage': list(locales), 'screenshot': ROOT + 'assets/home.png',
            'downloadUrl': REPO + '/releases/latest'}
    }
    translation = {key: messages[lang][key] for key in ('remote', 'pad', 'system')}
    guide = 'README.vi.md' if lang == 'vi' else 'README.md'
    prefix, ext = ('', 'png') if lang == 'en' else ('screens/' + lang + '-', 'webp')
    for view in ('remote', 'trackpad', 'apps'):
        assert (DOCS / 'assets' / (prefix + view + '.' + ext)).is_file()
    html = template.substitute(
        {k: escape(v) for k, v in {**labels, **translation}.items()},
        prefix=prefix, ext=ext, lang=lang, code=lang.upper(), root=ROOT, base=base, url=urls[lang],
        repo=REPO, alternates=alternates, menu=menu, schema=json.dumps(schema, ensure_ascii=False),
        readme=REPO + '/blob/main/' + guide, tailscale=REPO + '/blob/main/tailscale/' + guide)
    folder = DOCS / paths[lang]
    folder.mkdir(exist_ok=True)
    (folder / 'index.html').write_bytes(html.encode())
    markdown = [
        '# CineDeck OS · ' + labels['title'], labels['lead'],
        f"[{labels['download']}]({REPO}/releases/latest) · [{labels['preview']}]({urls[lang]}#preview)",
        '## ' + labels['phoneTitle'], labels['intro'],
        *(f"- **{translation[key]}** — {labels[text]}" for key, text in
          [('remote', 'direction'), ('pad', 'pointer'), ('system', 'controls')]),
        '## ' + labels['focusTitle'], labels['focus'],
        '## ' + labels['before'], labels['android'], labels['arm'],
        f"[{labels['guide']}]({REPO}/blob/main/{guide})",
        f"[Tailscale]({REPO}/blob/main/tailscale/{guide})",
        f"[{labels['license']}]({REPO}/blob/main/LICENSE) · © phuonghx",
    ]
    (folder / 'index.md').write_bytes(('\n\n'.join(markdown) + '\n').encode())

entries = ''.join(f'  <url><loc>{url}</loc></url>\n' for url in urls.values())
(DOCS / 'sitemap.xml').write_bytes((
    '<?xml version="1.0" encoding="UTF-8"?>\n'
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'
    + entries + '</urlset>\n').encode())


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
