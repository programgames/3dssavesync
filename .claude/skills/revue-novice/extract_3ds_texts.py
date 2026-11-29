"""Extract the French user-visible strings of the 3DS homebrew: first argument of T(fr, en) and the fr side of
`english ? "en" : "fr"`, grouped by enclosing function / case label. Usage: extract_3ds_texts.py <source dir> <out.md>"""
import re, sys, pathlib

GLYPHS = {0xE000: '[A]', 0xE001: '[B]', 0xE002: '[X]', 0xE003: '[Y]', 0xE004: '[L]', 0xE005: '[R]'}
BS = chr(92)
ESC = {'n': b'\n', 't': b'\t', '"': b'"', BS: BS.encode(), "'": b"'", '0': b'\0'}


def literal(src, i):
    """Parse consecutive C string literals from src[i:]; return (decoded text, end) or (None, i)."""
    out = bytearray()
    j = i
    got = False
    while True:
        k = j
        while k < len(src) and src[k] in ' \t\r\n':
            k += 1
        if k >= len(src) or src[k] != '"':
            break
        k += 1
        got = True
        while src[k] != '"':
            c = src[k]
            if c == BS:
                n = src[k + 1]
                if n == 'x':
                    m = re.match(r'[0-9A-Fa-f]+', src[k + 2:])
                    out.append(int(m.group(0)[-2:], 16))
                    k += 2 + len(m.group(0))
                    continue
                out += ESC.get(n, n.encode())
                k += 2
                continue
            out += c.encode('utf-8')
            k += 1
        j = k + 1
    if not got:
        return None, i
    s = out.decode('utf-8', 'replace')
    return ''.join(GLYPHS.get(ord(ch), ch) for ch in s), j


def main(srcdir, outpath):
    lines = []
    for f in sorted(pathlib.Path(srcdir).glob('*.c')):
        src = f.read_text(encoding='utf-8')
        ctx_at = [(m.start(), m.group(1)) for m in re.finditer(r'^(?:static\s+)?\w[\w \*]*?\b(\w+)\s*\([^;{]*\)\s*\{', src, re.M)
                  if m.group(1) not in ('if', 'switch', 'for', 'while')]
        ctx_at += [(m.start(), 'case ' + m.group(1)) for m in re.finditer(r'^\s*case (\w+):', src, re.M)]
        ctx_at.sort()
        found = []
        for m in re.finditer(r'\bT\(', src):
            s, _ = literal(src, m.end())
            if s is not None:
                found.append((m.start(), s))
        for m in re.finditer(r'english\s*\?\s*"', src):
            _, j = literal(src, m.end() - 1)
            rest = re.match(r'\s*:\s*', src[j:])
            if rest:
                fr, _ = literal(src, j + rest.end())
                if fr is not None:
                    found.append((m.start(), fr))
        found.sort()
        if not found:
            continue
        lines.append(f'\n## {f.name}\n')
        last = None
        for pos, s in found:
            ctx = max((c for c in ctx_at if c[0] <= pos), default=(0, '(top)'))[1]
            if ctx != last:
                lines.append(f'\n### {ctx}\n')
                last = ctx
            lines.append('- ' + s.replace('\n', ' ⏎ ').replace('\t', ' → '))
    pathlib.Path(outpath).write_text('\n'.join(lines) + '\n', encoding='utf-8')
    print(sum(1 for line in lines if line.startswith('- ')), 'strings')


main(*sys.argv[1:])
