#!/usr/bin/env bash
# Собирает предпросмотр для заказчика.
#   dist/start.html        — полная версия одним файлом (картинки и шрифты внутри)
#   dist/start-mobile.html — мобильная версия одним файлом
#   dist/raki-preview.zip / dist/raki-mobile.zip — те же файлы в архивах, без папок
#   dist/site/             — обычная папка сайта (для хостинга и локального сервера)
set -euo pipefail
cd "$(dirname "$0")"

SITE_DIR="dist/site"
rm -rf "$SITE_DIR" dist/start.html dist/start-mobile.html \
       dist/raki-preview.zip dist/raki-mobile.zip
mkdir -p "$SITE_DIR"
cp index.html mobile.html "$SITE_DIR/"
cp -r img vendor "$SITE_DIR/"

# в папку не попадают неиспользуемые исходники (остаются в репозитории)
for f in hero-scene.png hero-crayfish.png hero-crayfish-original.png hero-photo.png \
         hero-photo-crop.png bg-wood.png logo-white.png; do
  rm -f "$SITE_DIR/img/$f"
done

python3 pack.py index.html  dist/start.html
python3 pack.py mobile.html dist/start-mobile.html

# архивы: по одному файлу внутри, без папок
python3 - dist/start.html        dist/raki-preview.zip <<'PY'
import sys, zipfile
src, dst = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(dst, 'w', zipfile.ZIP_DEFLATED) as z:
    z.write(src, 'start.html')
PY
python3 - dist/start-mobile.html dist/raki-mobile.zip <<'PY'
import sys, zipfile
src, dst = sys.argv[1], sys.argv[2]
with zipfile.ZipFile(dst, 'w', zipfile.ZIP_DEFLATED) as z:
    z.write(src, 'start.html')
PY

echo "Готово:"
du -h dist/start.html dist/start-mobile.html dist/raki-preview.zip dist/raki-mobile.zip | sed 's/^/  /'
