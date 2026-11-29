"""Extract the French user-visible strings of the PC program: first argument of tr(fr, en) in client/*.go (tests left
out), grouped by function, and of {{t "fr" "en"}} in client/assistant.html, grouped by page of the settings.
Usage: extract_pc_texts.py <client dir> <out.md>"""
import json
import pathlib
import re
import sys

BS = chr(92)


def go_literal(src, i):
    """One Go string literal at src[i] ("..." or `...`): (text, end) or (None, i)."""
    if src[i] == '`':
        j = src.index('`', i + 1)
        return src[i + 1:j], j + 1
    if src[i] != '"':
        return None, i
    j = i + 1
    while src[j] != '"':
        j += 2 if src[j] == BS else 1
    return json.loads(src[i:j + 1].replace(BS + "'", "'")), j + 1


def go_expr(src, i):
    """Literals joined by + from src[i], whitespace and newlines allowed: (text, end) or (None, i)."""
    out, j = [], i
    while True:
        while src[j] in ' \t\r\n':
            j += 1
        s, k = go_literal(src, j)
        if s is None:
            break
        out.append(s)
        j = k
        m = re.match(r'\s*\+\s*', src[j:])
        if not m:
            break
        j += m.end()
    return (''.join(out), j) if out else (None, i)


def line(s):
    return '- ' + s.replace('\n', ' ⏎ ').replace('\t', ' → ')


def main(client, outpath):
    lines = []
    for f in sorted(pathlib.Path(client).glob('*.go')):
        if f.name.endswith('_test.go'):
            continue
        src = f.read_text(encoding='utf-8')
        funcs = [(m.start(), m.group(1)) for m in re.finditer(r'^func (?:\([^)]*\) )?(\w+)', src, re.M)]
        found = []
        for m in re.finditer(r'\btr\(', src):
            s, _ = go_expr(src, m.end())
            if s is not None:
                found.append((m.start(), s))
        if not found:
            continue
        lines.append(f'\n## {f.name}\n')
        last = None
        for pos, s in found:
            ctx = max((c for c in funcs if c[0] <= pos), default=(0, '(top)'))[1]
            if ctx != last:
                lines.append(f'\n### {ctx}\n')
                last = ctx
            lines.append(line(s))
    html = (pathlib.Path(client) / 'assistant.html').read_text(encoding='utf-8')
    marks = [(m.start(), 'page ' + m.group(1)) for m in re.finditer(r'data-page="(\w+)"', html)]
    marks += [(m.start(), 'script') for m in re.finditer(r'<script', html)]
    marks.sort()
    lines.append('\n## assistant.html (settings page in the browser)\n')
    last = None
    for m in re.finditer(r'\{\{t\s+', html):
        s, _ = go_literal(html, m.end())
        if s is None:
            continue
        ctx = max((c for c in marks if c[0] <= m.start()), default=(0, 'page head'))[1]
        if ctx != last:
            lines.append(f'\n### {ctx}\n')
            last = ctx
        lines.append(line(s))
    pathlib.Path(outpath).write_text('\n'.join(lines) + '\n', encoding='utf-8')
    print(sum(1 for x in lines if x.startswith('- ')), 'strings')


main(*sys.argv[1:])
