#!/usr/bin/env python3
"""Junta as propostas de uma pasta num só index.html, que abre sozinho em qualquer navegador.

Uso: python3 docs/propose/designer/join.py docs/propose/designer/<data>-<ecrã>
"""
import json
import pathlib
import re
import sys

folder = pathlib.Path(sys.argv[1])


def whole(page):
    """A página com os estilos e os scripts lá dentro."""
    text = page.read_text()
    text = re.sub(r'<link rel="stylesheet" href="([^"]+)">', lambda m: f'<style>{(folder / m[1]).read_text()}</style>', text)
    return re.sub(r'<script src="([^"]+)"></script>', lambda m: f'<script>{(folder / m[1]).read_text()}</script>', text)


pages = {page.stem[-1]: whole(page) for page in sorted(folder.glob('proposta-?.html'))}
# «</» e «<!--» dentro de um script acabariam com ele.
data = json.dumps(pages, ensure_ascii=False).replace('</', '<\\/').replace('<!--', '<\\!--')
(folder / 'index.html').write_text(f'''<!doctype html>
<html lang="pt">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Propostas de desenho</title>
<!-- Gerado por docs/propose/designer/join.py: não editar à mão. -->
<style>html, body {{ margin: 0; height: 100%; background: #07090f; }} iframe {{ display: block; width: 100%; height: 100%; border: 0; }}</style></head>
<body><iframe title="Proposta"></iframe>
<script>
const PAGES = {data};
const show = one => {{ if (PAGES[one]) document.querySelector('iframe').srcdoc = PAGES[one]; }};
addEventListener('message', event => show(event.data.proposal));
show(Object.keys(PAGES).pop());
</script></body></html>
''')
