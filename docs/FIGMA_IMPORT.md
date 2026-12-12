# Перенос концепта «Атмосферный» в Figma

## Подготовленные файлы

- `assets/references/concept-final.png` — исходный концепт.
- `assets/references/concept-desktop.png` — десктоп, 1100×988.
- `assets/references/concept-desktop-1800.png` — десктоп для импорта, 1800×1617.
- `assets/references/concept-mobile.png` — мобильная версия, 300×948.
- `assets/references/concept-mobile-900.png` — мобильная для импорта, 900×2844.
- `assets/references/concept-hero.png` — первый экран отдельно.

## Что поправить после импорта

- «Букеты для варки» заменить на «Букеты и подарки».
- Добавить блок «Популярные позиции» с карточками товаров: фото, размер, вес, цена, наличие, кнопка.
- Проверить, что нет крабов, креветок, опта, скидок, акций, отзывов, калькулятора и онлайн-оплаты.
- Цены, телефон и адрес — плейсхолдеры.

## Вариант 1 — Figma Agent

1. Откройте Figma Design и создайте файл.
2. Создайте страницы: `00 References`, `01 Foundations`, `02 Components`, `03 Desktop`, `04 Mobile`, `05 Prototype`.
3. На `00 References` положите `concept-desktop-1800.png` и `concept-mobile-900.png`, заблокируйте слои.
4. На `03 Desktop` создайте фрейм 1440 px.
5. Перетащите `concept-desktop-1800.png` на canvas.
6. Нажмите `Cmd/Ctrl + Enter` или откройте Figma Agent.
7. Вставьте промпт:

```text
Convert this screenshot into editable Figma layers.
Rebuild the desktop landing page at 1440 px width.

Preserve the warm atmospheric style: dark wood/brown background,
cream text, gold accents, crayfish red. Keep the header, hero with
the slogan "Свежесть. Качество. Доставка." and subtitle
"Пять размеров, честный вес, быстрый заказ", category cards,
advantages, cooking block and footer.

Use Auto Layout for header, cards and buttons. Name layers semantically.
Recreate the logo and icons as vectors. Keep photos as image fills.
Replace "Букеты для варки" with "Букеты и подарки".
Do not flatten the design.
```

8. Повторите для мобильной версии на `04 Mobile`, фрейм 390 px:

```text
Convert this mobile screenshot into editable Figma layers at 390 px width.
Preserve the same warm atmospheric style and content.
Use Auto Layout for header, category cards, advantages,
cooking block and footer. Name layers semantically.
Replace "Букеты для варки" with "Букеты и подарки".
Do not flatten the design.
```

9. Проверьте текст, шрифты, отступы, фото и иконки.

## Вариант 2 — Crafttor

1. Figma → Plugins → **Image to Figma Design by Crafttor**.
2. Установите и войдите в бесплатный аккаунт.
3. Загрузите `concept-desktop-1800.png`.
4. Выберите **Turbo** и нажмите **Detect & Create**.
5. Повторите для `concept-mobile-900.png`.
6. Исправьте текст и соберите компоненты вручную.

Ссылка: https://www.figma.com/community/plugin/1417763374654877658/image-to-figma-design-screenshot-to-editable-layers-html

## Вариант 3 — вручную

1. Поставьте `concept-desktop-1800.png` на фон с прозрачностью 25–30%.
2. Заблокируйте слой.
3. Соберите фрейм 1440 px: шапка, hero, категории, преимущества, приготовление, футер.
4. Используйте Auto Layout и компоненты.
5. Сверяйте цвета и отступы пипеткой.
6. Мобильную версию соберите из тех же компонентов на 390 px.

## Палитра из концепта

- `#0E0802` — почти чёрный, шапка и футер.
- `#231508` — тёмное дерево.
- `#3E2510` — тёплый коричневый.
- `#482E19` — светлый коричневый.
- `#EBCCA2` — кремовый, основной светлый фон.
- `#C59B5F` — приглушённое золото.
- `#D88434` — оранжево-золотой акцент, логотип.
- `#772206` — раковый красный.
- `#6D0B01` — тёмный раковый красный.
- `#F1D7B7` — светлый кремовый текст.

Проверить контраст: кремовый текст на тёмном дереве; золото на тёмном; белый текст на красной кнопке.

## Типографика

- Заголовки: `Playfair Display` — близко к концепту, поддерживает кириллицу.
- Текст: `Golos Text` — чистый, хорошо читается.
- Альтернатива: `Cormorant Garamond` + `Manrope`.

Создайте текстовые стили:
- H1: 56/60 desktop, 36/40 mobile.
- H2: 40/44 desktop, 28/32 mobile.
- H3: 28/32 desktop, 22/26 mobile.
- Body: 16/24.
- Small: 14/20.

## Компоненты

- Кнопки: primary (кремовая), secondary (прозрачная с рамкой), ghost.
- Поля ввода.
- Карточка категории.
- Карточка товара.
- Бейдж наличия.
- Шапка.
- Футер.
- Блок преимущества.
- Блок приготовления.

Состояния: default, hover, focus, disabled, loading, error.

## Что дальше

После импорта и чистки:
1. Соберите прототип: главная → каталог → карточка → корзина → оформление → «Заказ принят».
2. Проверьте 360 / 768 / 1280.
3. Экспортируйте иконки в SVG, фото в WebP.
4. Перенесите токены в Tailwind config.
5. Верстайте на Go + templ + HTMX.
