#!/usr/bin/env python3
"""Harbor finish check (Ben 2026-12-15, Harbor finish pass H10).

Harbor's own pages must use the named steps from lib/harbor/harbor-sea.css
instead of typing sizes, corners, colours and speeds by hand:

  text   var(--fs-1) .. var(--fs-6)      12 / 14 / 16 / 20 / 24 / 30 px
  corner var(--r-s) var(--r-b) var(--r-c) var(--r-pill)   6 / 10 / 14 / round
  colour var(--text) var(--accent) var(--surface-1) ... (the Harbor Calm names)
  speed  var(--speed-out) var(--speed-in) var(--speed-slow)

It counts what is still hand-typed in each file and compares it with
baseline.json. A count may go down, never up. After removing some, run
`python3 tools/harbor-finish/check.py --update` and commit baseline.json.
"""
import json, pathlib, re, sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
HARBOR = ROOT / 'app/frontend/src/lib/harbor'
BASE = pathlib.Path(__file__).with_name('baseline.json')
# The rulebook itself, the unused old look, and the retro themes (they copy Windows on purpose).
SKIP = {'harbor-sea.css', 'harbor-bold.css', 'harbor-skins.css', 'HarborTaskbar.svelte', 'HarborTitleBar.svelte'}

STYLE = re.compile(r'<style[^>]*>(.*?)</style>', re.S)
SIZE = re.compile(r'font-size\s*:\s*[0-9.]+px|font\s*:[^;{}]*?\b[0-9.]+px')
RADIUS = re.compile(r'border-radius\s*:\s*[^;{}]*?\b[1-9][0-9.]*px')
COLOUR = re.compile(r'#[0-9a-fA-F]{3,8}\b|\brgba?\(\s*[0-9]')
SPEED = re.compile(r'(?:transition|animation)[a-z-]*\s*:[^;{}]*?\b[0-9.]+m?s\b')


def css_of(path):
    text = path.read_text(encoding='utf-8')
    if path.suffix == '.svelte':
        return '\n'.join(STYLE.findall(text))
    return text


def counts():
    out = {}
    for path in sorted(list(HARBOR.glob('*.svelte')) + list(HARBOR.glob('*.css'))):
        if path.name in SKIP:
            continue
        css = re.sub(r'/\*.*?\*/', '', css_of(path), flags=re.S)
        c = {'sizes': len(SIZE.findall(css)), 'corners': len(RADIUS.findall(css)),
             'colours': len(COLOUR.findall(css)), 'speeds': len(SPEED.findall(css))}
        if any(c.values()):
            out[path.name] = c
    return out


def main():
    now = counts()
    if '--update' in sys.argv:
        BASE.write_text(json.dumps(now, indent=1, sort_keys=True) + '\n')
        print('baseline.json updated')
        return 0
    base = json.loads(BASE.read_text()) if BASE.exists() else {}
    bad = []
    for name, c in now.items():
        was = base.get(name, {})
        for k, v in c.items():
            if v > was.get(k, 0):
                bad.append(f'{name}: {v} hand-typed {k} (was {was.get(k, 0)})')
    total = {k: sum(c[k] for c in now.values()) for k in ('sizes', 'corners', 'colours', 'speeds')}
    print('Harbor hand-typed values now:', total)
    if bad:
        print('\nThese Harbor files type more sizes/corners/colours/speeds by hand than before.')
        print('Use the named steps in lib/harbor/harbor-sea.css instead (see the top of this script).\n')
        print('\n'.join(bad))
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
