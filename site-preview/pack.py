#!/usr/bin/env python3
"""Упаковывает страницу в один автономный файл: картинки, шрифты и Tailwind внутрь.

Использование: python3 pack.py index.html dist/start.html
"""
import base64
import io
import mimetypes
import os
import re
import sys


def main(src, dst):
    root = os.path.dirname(os.path.abspath(src))
    html = open(src, encoding='utf-8').read()

    def data_uri(path, max_w=800, quality=78):
        full = os.path.join(root, path)
        mime = mimetypes.guess_type(full)[0] or 'application/octet-stream'
        raw = open(full, 'rb').read()
        if mime == 'image/png':
            from PIL import Image
            im = Image.open(full)
            if im.width > 160:
                im = im.resize((160, round(im.height * 160 / im.width)), Image.LANCZOS)
            buf = io.BytesIO()
            im.save(buf, 'PNG', optimize=True)
            raw = buf.getvalue()
        elif mime == 'image/jpeg':
            from PIL import Image
            im = Image.open(full).convert('RGB')
            limit = 1400 if os.path.basename(full).startswith('hero-') else max_w
            if im.width > limit:
                im = im.resize((limit, round(im.height * limit / im.width)), Image.LANCZOS)
            buf = io.BytesIO()
            im.save(buf, 'JPEG', quality=quality, optimize=True, progressive=True)
            raw = buf.getvalue()
        return 'data:%s;base64,%s' % (mime, base64.b64encode(raw).decode())

    css_path = os.path.join(root, 'vendor/fonts.css')
    if os.path.exists(css_path):
        css = open(css_path, encoding='utf-8').read()
        css = re.sub(r'url\((fonts/[^)]+)\)',
                     lambda m: 'url(%s)' % data_uri('vendor/' + m.group(1)), css)
        html = html.replace('<link rel="stylesheet" href="vendor/fonts.css">',
                            '<style>\n' + css + '\n</style>')

    tw_path = os.path.join(root, 'vendor/tailwind.js')
    if os.path.exists(tw_path):
        tw = open(tw_path, encoding='utf-8').read()
        html = html.replace('<script src="vendor/tailwind.js"></script>',
                            '<script>\n' + tw + '\n</script>')

    paths = set(re.findall(r'img/[A-Za-z0-9._-]+\.(?:png|jpg|jpeg)', html))
    for p in sorted(paths):
        html = html.replace(p, data_uri(p))

    os.makedirs(os.path.dirname(dst) or '.', exist_ok=True)
    open(dst, 'w', encoding='utf-8').write(html)
    print('%-26s %.1f МБ' % (os.path.basename(dst), os.path.getsize(dst) / 1048576))


if __name__ == '__main__':
    main(sys.argv[1], sys.argv[2])
